# 111 · Build: PagedAttention's KV block manager  `[build]`

**Paper:** Kwon et al., *Efficient Memory Management for Large Language
Model Serving with PagedAttention* (SOSP 2023). This is the idea behind
vLLM.

## The problem

While generating, an LLM keeps the keys and values of every previous token
(the **KV cache**) so it does not recompute them. Old servers reserved one
big contiguous chunk per request, sized for the maximum length. Most of it
sat empty, so GPUs fit far fewer requests than they could. The paper
measured 60 to 80 percent of KV memory wasted.

## The idea: virtual memory for the KV cache

Split KV memory into fixed-size **blocks** (say 16 tokens each). Each
sequence has a **block table** mapping its logical blocks to physical
blocks, exactly like an OS page table maps virtual pages to physical
frames. Blocks are allocated only when needed, so waste is at most one
partly filled block per sequence.

```
seq 7 block table: [ 3, 0, 5 ]         physical blocks
                     │  │  └──────────► [5] ■■□□  (2 of 4 slots used)
                     │  └─────────────► [0] ■■■■
                     └────────────────► [3] ■■■■
```

Bonus: **sharing**. With parallel sampling or beam search, several
sequences share the same prompt. Instead of copying it, they point at the
SAME physical blocks and each block keeps a **reference count**. When a
sequence wants to append into a shared, partly filled block, it first
gets a private copy: **copy-on-write**, again just like `fork()` in an OS.

You will build the bookkeeping (no actual tensors, just counts).

## API (in `paged.go`, package `paged`)

```go
var ErrOutOfBlocks = errors.New("out of KV cache blocks")
var ErrUnknownSeq  = errors.New("unknown sequence")
var ErrSeqExists   = errors.New("sequence already exists")

func NewBlockManager(numBlocks, blockSize int) *BlockManager

func (bm *BlockManager) AddSequence(seq int) error        // empty sequence, no blocks yet
func (bm *BlockManager) AppendToken(seq int) error        // see rules below
func (bm *BlockManager) Fork(parent, child int) error     // child shares parent's blocks
func (bm *BlockManager) Free(seq int) error               // release the sequence

func (bm *BlockManager) BlockTable(seq int) []int         // physical block IDs, in order (a copy)
func (bm *BlockManager) NumTokens(seq int) int
func (bm *BlockManager) RefCount(block int) int
func (bm *BlockManager) FreeBlocks() int
```

## Rules, step by step

1. Physical blocks are numbered `0 .. numBlocks-1`. When you need a block,
   always take the **lowest-numbered free block** (keeps tests
   deterministic). A freshly taken block has reference count 1.

2. `AppendToken(seq)` adds one token:
   - If the sequence has no blocks, or its last block is full
     (`NumTokens % blockSize == 0`), take a new block and append it to the
     block table.
   - Else, if the last block is **shared** (`RefCount > 1`): copy-on-write.
     Take a new block, decrement the old block's count, and put the new
     block in the last slot of this sequence's table.
   - Otherwise just use the free slot in the last block.
   - Then increment the sequence's token count.
   - If a block is needed but none are free, return `ErrOutOfBlocks` and
     change **nothing**.

3. `Fork(parent, child)`: `child` gets a copy of the parent's block table
   (a new slice!) and token count. Every block in it gets `RefCount + 1`.
   Errors: unknown parent gives `ErrUnknownSeq`, existing child gives
   `ErrSeqExists`.

4. `Free(seq)`: decrement every block in its table; blocks reaching 0
   become free again. Forget the sequence.

5. Unknown sequences: `AppendToken` and `Free` return `ErrUnknownSeq`;
   `BlockTable` returns nil and `NumTokens` returns 0.
   `AddSequence` on an existing id returns `ErrSeqExists`.

## Done when

All tests pass. Then read section 4 of the paper and notice you just
wrote its core data structure.
