package paged

import (
	"errors"
	"slices"
	"testing"
)

func appendN(t *testing.T, bm *BlockManager, seq, n int) {
	t.Helper()
	for range n {
		if err := bm.AppendToken(seq); err != nil {
			t.Fatalf("AppendToken(%d): %v", seq, err)
		}
	}
}

func TestPagedAttention(t *testing.T) {
	t.Run("blocks allocated lazily at boundaries", func(t *testing.T) {
		bm := NewBlockManager(8, 4)
		bm.AddSequence(1)
		if len(bm.BlockTable(1)) != 0 {
			t.Fatal("a new sequence has no blocks")
		}
		appendN(t, bm, 1, 4)
		if got := bm.BlockTable(1); !slices.Equal(got, []int{0}) {
			t.Fatalf("after 4 tokens: %v, want [0]", got)
		}
		appendN(t, bm, 1, 1)
		if got := bm.BlockTable(1); !slices.Equal(got, []int{0, 1}) {
			t.Fatalf("after 5 tokens: %v, want [0 1]", got)
		}
		if bm.NumTokens(1) != 5 || bm.FreeBlocks() != 6 {
			t.Fatalf("tokens=%d free=%d", bm.NumTokens(1), bm.FreeBlocks())
		}
	})
	t.Run("lowest free block first", func(t *testing.T) {
		bm := NewBlockManager(8, 2)
		bm.AddSequence(1)
		bm.AddSequence(2)
		appendN(t, bm, 1, 4) // blocks 0,1
		appendN(t, bm, 2, 2) // block 2
		bm.Free(1)
		bm.AddSequence(3)
		appendN(t, bm, 3, 3)
		if got := bm.BlockTable(3); !slices.Equal(got, []int{0, 1}) {
			t.Fatalf("seq 3 = %v, want reuse of [0 1]", got)
		}
	})
	t.Run("out of blocks changes nothing", func(t *testing.T) {
		bm := NewBlockManager(2, 2)
		bm.AddSequence(1)
		appendN(t, bm, 1, 4)
		if err := bm.AppendToken(1); !errors.Is(err, ErrOutOfBlocks) {
			t.Fatalf("err = %v, want ErrOutOfBlocks", err)
		}
		if bm.NumTokens(1) != 4 || len(bm.BlockTable(1)) != 2 {
			t.Fatal("a failed append must not change the sequence")
		}
	})
	t.Run("fork shares blocks", func(t *testing.T) {
		bm := NewBlockManager(8, 4)
		bm.AddSequence(1)
		appendN(t, bm, 1, 6) // blocks 0 (full), 1 (half)
		if err := bm.Fork(1, 2); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(bm.BlockTable(2), []int{0, 1}) || bm.NumTokens(2) != 6 {
			t.Fatalf("child table %v tokens %d", bm.BlockTable(2), bm.NumTokens(2))
		}
		if bm.RefCount(0) != 2 || bm.RefCount(1) != 2 || bm.FreeBlocks() != 6 {
			t.Fatal("forking must not allocate, only bump reference counts")
		}
	})
	t.Run("copy on write", func(t *testing.T) {
		bm := NewBlockManager(8, 4)
		bm.AddSequence(1)
		appendN(t, bm, 1, 6)
		bm.Fork(1, 2)
		appendN(t, bm, 2, 1) // writes into shared half-full block 1: must copy
		if got := bm.BlockTable(2); !slices.Equal(got, []int{0, 2}) {
			t.Fatalf("child after write = %v, want [0 2]", got)
		}
		if got := bm.BlockTable(1); !slices.Equal(got, []int{0, 1}) {
			t.Fatalf("parent changed to %v, it must keep [0 1]", got)
		}
		if bm.RefCount(1) != 1 || bm.RefCount(2) != 1 || bm.RefCount(0) != 2 {
			t.Fatalf("refcounts 0:%d 1:%d 2:%d", bm.RefCount(0), bm.RefCount(1), bm.RefCount(2))
		}
		appendN(t, bm, 1, 1) // parent now owns block 1 alone: no copy
		if got := bm.BlockTable(1); !slices.Equal(got, []int{0, 1}) {
			t.Fatalf("parent = %v, an unshared block must not be copied", got)
		}
	})
	t.Run("shared full block needs no copy", func(t *testing.T) {
		bm := NewBlockManager(8, 4)
		bm.AddSequence(1)
		appendN(t, bm, 1, 4)
		bm.Fork(1, 2)
		appendN(t, bm, 2, 1)
		if got := bm.BlockTable(2); !slices.Equal(got, []int{0, 1}) || bm.RefCount(0) != 2 {
			t.Fatalf("child = %v refcount(0)=%d; full shared blocks stay shared", got, bm.RefCount(0))
		}
	})
	t.Run("block table is a copy", func(t *testing.T) {
		bm := NewBlockManager(4, 2)
		bm.AddSequence(1)
		appendN(t, bm, 1, 2)
		bt := bm.BlockTable(1)
		bt[0] = 99
		if bm.BlockTable(1)[0] != 0 {
			t.Fatal("BlockTable must return a copy")
		}
		bm.Fork(1, 2)
		appendN(t, bm, 2, 2)
		if len(bm.BlockTable(1)) != 1 {
			t.Fatal("child append changed the parent's table: Fork must copy the slice")
		}
	})
	t.Run("free releases at refcount zero", func(t *testing.T) {
		bm := NewBlockManager(8, 4)
		bm.AddSequence(1)
		appendN(t, bm, 1, 8)
		bm.Fork(1, 2)
		bm.Free(1)
		if bm.FreeBlocks() != 6 {
			t.Fatalf("blocks still used by seq 2 were freed: free=%d", bm.FreeBlocks())
		}
		bm.Free(2)
		if bm.FreeBlocks() != 8 {
			t.Fatalf("free=%d, want 8", bm.FreeBlocks())
		}
	})
	t.Run("errors", func(t *testing.T) {
		bm := NewBlockManager(4, 4)
		bm.AddSequence(1)
		if !errors.Is(bm.AddSequence(1), ErrSeqExists) {
			t.Error("duplicate AddSequence")
		}
		if !errors.Is(bm.AppendToken(9), ErrUnknownSeq) || !errors.Is(bm.Free(9), ErrUnknownSeq) {
			t.Error("unknown sequence errors")
		}
		if !errors.Is(bm.Fork(9, 10), ErrUnknownSeq) || !errors.Is(bm.Fork(1, 1), ErrSeqExists) {
			t.Error("fork errors")
		}
		if bm.BlockTable(9) != nil || bm.NumTokens(9) != 0 {
			t.Error("unknown sequence lookups")
		}
	})
}
