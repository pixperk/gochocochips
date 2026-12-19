«package paged

import (
	"errors"
	"slices"
)

var (
	ErrOutOfBlocks = errors.New("out of KV cache blocks")
	ErrUnknownSeq  = errors.New("unknown sequence")
	ErrSeqExists   = errors.New("sequence already exists")
)

type sequence struct {
	blocks []int
	tokens int
}

// BlockManager tracks KV cache blocks for many sequences.
type BlockManager struct {
	blockSize int
	refs      []int
	seqs      map[int]*sequence
}

// NewBlockManager creates a manager with numBlocks blocks of blockSize tokens.
func NewBlockManager(numBlocks, blockSize int) *BlockManager {
	return &BlockManager{blockSize: blockSize, refs: make([]int, numBlocks), seqs: map[int]*sequence{}}
}

func (bm *BlockManager) take() (int, bool) {
	for i, r := range bm.refs {
		if r == 0 {
			bm.refs[i] = 1
			return i, true
		}
	}
	return -1, false
}

// AddSequence registers an empty sequence.
func (bm *BlockManager) AddSequence(seq int) error {
	if _, ok := bm.seqs[seq]; ok {
		return ErrSeqExists
	}
	bm.seqs[seq] = &sequence{}
	return nil
}

// AppendToken adds one token to seq, allocating or copying blocks as needed.
func (bm *BlockManager) AppendToken(seq int) error {
	s, ok := bm.seqs[seq]
	if !ok {
		return ErrUnknownSeq
	}
	switch {
	case len(s.blocks) == 0 || s.tokens%bm.blockSize == 0:
		b, ok := bm.take()
		if !ok {
			return ErrOutOfBlocks
		}
		s.blocks = append(s.blocks, b)
	case bm.refs[s.blocks[len(s.blocks)-1]] > 1:
		b, ok := bm.take()
		if !ok {
			return ErrOutOfBlocks
		}
		last := len(s.blocks) - 1
		bm.refs[s.blocks[last]]--
		s.blocks[last] = b
	}
	s.tokens++
	return nil
}

// Fork makes child share all of parent's blocks.
func (bm *BlockManager) Fork(parent, child int) error {
	p, ok := bm.seqs[parent]
	if !ok {
		return ErrUnknownSeq
	}
	if _, ok := bm.seqs[child]; ok {
		return ErrSeqExists
	}
	for _, b := range p.blocks {
		bm.refs[b]++
	}
	bm.seqs[child] = &sequence{blocks: slices.Clone(p.blocks), tokens: p.tokens}
	return nil
}

// Free releases seq's blocks.
func (bm *BlockManager) Free(seq int) error {
	s, ok := bm.seqs[seq]
	if !ok {
		return ErrUnknownSeq
	}
	for _, b := range s.blocks {
		bm.refs[b]--
	}
	delete(bm.seqs, seq)
	return nil
}

// BlockTable returns a copy of seq's block table.
func (bm *BlockManager) BlockTable(seq int) []int {
	s, ok := bm.seqs[seq]
	if !ok {
		return nil
	}
	return slices.Clone(s.blocks)
}

// NumTokens returns the token count of seq.
func (bm *BlockManager) NumTokens(seq int) int {
	if s, ok := bm.seqs[seq]; ok {
		return s.tokens
	}
	return 0
}

// RefCount returns how many sequences use block.
func (bm *BlockManager) RefCount(block int) int { return bm.refs[block] }

// FreeBlocks counts unused blocks.
func (bm *BlockManager) FreeBlocks() int {
	n := 0
	for _, r := range bm.refs {
		if r == 0 {
			n++
		}
	}
	return n
}
¦package paged

// Read README.md, then build the block manager here.
»
