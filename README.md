# gochocochips 🍪

**Learn Go by fixing tiny broken programs, one chip at a time. Build a real Raft along the way.**

Like [ziglings](https://codeberg.org/ziglings/exercises) and rustlings, but for Go:
165 small exercises that go from `Hello, gopher` to a linearizable key-value
store replicated with Raft, served over HTTP and gRPC, packaged in a container
and deployed as a Kubernetes StatefulSet.

Every exercise is a little program that does not work yet. You fix it, the
runner checks it, you move on. Along the way you build **chocodb**, a
replicated key-value store, piece by piece: Raft roles in chapter 1, the log
in chapter 2, the state machine in chapter 3, election timers in chapter 8,
parallel vote requests in chapter 9... until the capstone puts it all together.

```
  ┌─ Chapter 08: Channels
  │ Don't communicate by sharing memory; share memory by communicating.
  └─
  ✓ 086_close_broadcast  Crunchy. Next one.
  ────────────────────────────────────────────────────────────────
  ✗ 087_raft_election_timer  The election timer loop [raft]
    chapter 08 · Channels ·  fill in the blanks
    edit: exercises/087_raft_election_timer/

  It does not compile yet:
    exercises/087_raft_election_timer/main.go:42:5: illegal character U+003F '?'

  score this run: 0/100   best: 0/100   attempts: 1
  → go run ./cmd/choco hint  (2 of 2 hints left, free, no penalty)
  → the solution unlocks after 2 more failed attempt(s)
```

## Quick start

You need **Go 1.24 or newer** (1.23 works for most of it) and git.

```sh
git clone https://github.com/pixperk/gochocochips
cd gochocochips
go run ./cmd/choco watch
```

Open the file it points to in your editor, fix it, save. Watch mode re-checks
on every save and moves you forward when you get it right.

Prefer a binary? `go build -o choco ./cmd/choco && ./choco watch`.

## Two kinds of exercises

**Fill in the blanks** (146 of them). The code has `???` where something is
missing, or compiles but behaves wrong (a data race, a deadlock, a leaked
goroutine, a security hole). The comments at the top of each file teach the
concept, then the code makes you use it. Most print something and are graded
against the expected output.

**Build it** (19 of them, marked `[build]`). No code at all, just a
`README.md` with a goal and step by step instructions, and a test file that
grades you. You write the package from scratch: an LRU cache, a sharded map,
Docker's errdefs, a batcher, ParallelMap, a supervisor, PagedAttention's block
manager, a JWT-style token signer, auth middleware, a mutation-tested test suite, Raft itself, a Dockerfile
and Kubernetes manifests.

## Hints, attempts, grades

- **Hints are free and encouraged.** `choco hint` shows the first hint; run it
  again for a more specific one. Each exercise has 2 or 3 levels.
- **An attempt** is a failed check of code you actually changed. Saving the same
  broken code twice is still one attempt.
- **The solution unlocks after 3 failed attempts.** `choco solution` prints the
  reference solution. Read it, close it, write yours from memory.
- **Partial credit.** Every run gets a score out of 100: the share of expected
  output lines you got right, or the share of tests that pass for build
  exercises. Your best score is remembered.
- **Grades:** solved on your own = 100, solved after viewing the solution = 60,
  not solved yet = your best partial score (capped at 90). `choco status`
  shows per chapter averages and an overall grade.
- **Progress is saved in `progress.json`** at the repo root. Commit it if you
  want to continue on another machine.

## Commands

| Command | What it does |
|---|---|
| `go run ./cmd/choco` | check exercises in order, stop at the first one that needs you |
| `go run ./cmd/choco watch` | same, and re-check every time you save (recommended) |
| `go run ./cmd/choco hint [n]` | next hint for the current exercise (or exercise n) |
| `go run ./cmd/choco solution [n]` | reference solution, after 3 failed attempts |
| `go run ./cmd/choco run <n>` | check one exercise out of order |
| `go run ./cmd/choco reset <n>` | restore an exercise to its starting state |
| `go run ./cmd/choco status` | grades and progress per chapter |
| `go run ./cmd/choco list` | every exercise and its state |

Set `NO_COLOR=1` to disable colors.

## The course

| Ch | Exercises | Topic | Highlights |
|---|---|---|---|
| 01 | 001-012 | Warm-up: the basics | variables, iota byte sizes, conversions, `for` in all its forms, closures, `defer`'s two rules, Raft roles and quorums, xorshift election timeouts with bit tricks, numerically stable softmax |
| 02 | 013-026 | Collections: arrays, slices, maps, strings | slices vs arrays, **the slice aliasing trap**, `slices`/`maps` packages, UTF-8 runes, parsing Docker image refs, scaled dot-product attention, **online softmax (FlashAttention)**, training a BPE tokenizer, speculative decoding, the Raft log, AppendEntries reconciliation, vote counting |
| 03 | 027-037 | Structs, methods and interfaces | pointer receivers, functional options (grpc style), implicit interfaces, `Stringer`, Kubernetes watch events with type switches, embedding as decoration, **the nil interface gotcha**, `io` composition, a replicated state machine, *build: a simulated network* |
| 04 | 038-048 | Errors done right | sentinels (etcd's `ErrProposalDropped`), `%w` wrapping, `errors.As`, behavior-based errors, `errors.Join` validation, panic/recover boundaries, never losing a `Close` error, *build: Docker's errdefs*, *build: PagedAttention's KV block manager (vLLM)*, `NotLeaderError` redirects |
| 05 | 049-054 | Generics | constraints and `~`, a Kubernetes-style `Set[T]`, a generic priority queue, *build: generic LRU*, commit index by quorum (etcd's algorithm) |
| 06 | 055-065 | Iterators and the standard library | range-over-func, hiding Kubernetes pagination behind `iter.Seq2`, multi-key sorting, temperature/top-k/nucleus sampling, `time` layouts, strict JSON, kubectl-style `tabwriter` tables, `bufio` and the 64 KiB line trap, crash-safe atomic file writes, `embed`, checksummed WAL records with torn-write detection |
| 07 | 066-076 | Goroutines and the sync package | WaitGroup, data races and the race detector, RWMutex and **copied locks**, `OnceValues`, CAS loops, multi-head attention and mixture-of-experts routing on goroutines, `sync.Cond` appliers, the leaky `sync.Pool` buffer, never holding a lock across a call, *build: sharded map* |
| 08 | 077-088 | Channels | unbuffered rendezvous, semaphores, close/range, directional types, `select` event loops, non-blocking ops, reusable timers, tickers, **nil channels**, close as broadcast, the Raft election timer, `applyCh` |
| 09 | 089-100 | Concurrency patterns from the classics | Pike's generators, the Go blog's pipelines with cancellation, fan-in, bounded parallelism, errgroup from scratch, token bucket, a pub/sub broker, hedged requests ("The Tail at Scale"), continuous batching (Orca, vLLM), parallel RequestVote, *build: size-or-time batcher* |
| 10 | 101-107 | Context, cancellation and deadlines | cancellation trees, deadlines that only shrink, safe values, causes, `AfterFunc`, RPC deadlines and node shutdown, *build: ParallelMap* |
| 11 | 108-116 | Advanced concurrency in real systems | deadlocks and lock ordering, singleflight, circuit breakers with an injected clock, **the Kubernetes workqueue**, etcd's wait registry, lock-free config reloads, the memory model, etcd's single-owner propose loop, *build: a supervisor with backoff* |
| 12 | 117-123 | HTTP services | Go 1.22 routing patterns, careful JSON endpoints, middleware, clients that do not hang, graceful shutdown, *build: versioned KV API with optimistic concurrency*, 307 redirects to the Raft leader |
| 13 | 124-132 | Security and authentication | timing-safe compares, `crypto/rand`, path traversal, shell and argument injection, hardened servers and cookies, slog secret redaction, TLS without `InsecureSkipVerify`, *build: HMAC tokens*, *build: auth + RBAC + per-key rate limits* |
| 14 | 133-140 | Testing, fuzzing and performance | table-driven tests, `t.Helper`/`TempDir`/`Setenv`/`Cleanup`, allocation budgets with `AllocsPerRun`, escape analysis (`-gcflags=-m`), struct padding and false sharing, fuzzing a wire format, `pprof` on an admin port, *build: a test suite graded by mutation testing* |
| 15 | 141-144 | **Raft: the capstone** | *build:* Figure 2 receiver rules, elections and replication on an unreliable simulated network, persistence across crashes, a linearizable KV store with duplicate detection. Tested like the MIT 6.5840 labs. |
| 16 | 145-149 | gRPC | unary services and status codes, deadline propagation, interceptors and metadata, server streaming (etcd Watch), Raft RPCs over gRPC |
| 17 | 150-154 | Redis | go-redis basics, cache-aside with singleflight, atomic pipelines, distributed locks done carefully (and Kleppmann's warning), *build: sliding-window limiter on sorted sets* |
| 18 | 155-160 | Postgres | pgx and SQL injection, transactions with row locks in a consistent order, a `FOR UPDATE SKIP LOCKED` job queue, migrations with advisory locks, `LISTEN/NOTIFY`, batches and `COPY` |
| 19 | 161-165 | Shipping it: Docker and Kubernetes | twelve-factor config, liveness vs readiness and SIGTERM, StatefulSet identity, *build: a production Dockerfile*, *build: Kubernetes manifests for a Raft cluster* |

### AI systems, woven in

There is no separate AI chapter. Ideas from the papers show up wherever
the Go they need is taught: softmax with loops (ch 1), attention, FlashAttention's
online softmax, BPE and speculative decoding with slices and maps (ch 2),
vLLM's PagedAttention block manager with errors and structs (ch 4),
sampling with sorting (ch 6), multi-head attention and mixture-of-experts
on goroutines (ch 7), and continuous batching next to the batcher (ch 9).

### The Raft thread

24 exercises tagged `[raft]` build chocodb step by step:

Raft roles and quorums (010) → Randomized timeouts with bit tricks (011) → The Raft log (024) → AppendEntries log reconciliation (025) → Counting votes with a set (026) → The replicated state machine (036) → Build: a simulated network (037) → NotLeaderError and redirects (048) → Commit index by quorum (generic) (054) → WAL records: length, CRC, torn writes (065) → The applier loop with sync.Cond (073) → Never hold a lock across a call (075) → The election timer loop (087) → applyCh: Raft talks to the service (088) → Parallel RequestVote, decide early (099) → RPC deadlines and node shutdown (106) → Single-owner node loop and Propose (115) → Redirect writes to the leader (307!) (123) → Raft capstone 1: Figure 2 receiver rules (141) → Raft capstone 2: elections and replication (142) → Raft capstone 3: persistence (143) → Raft capstone 4: linearizable KV (144) → Raft RPCs over gRPC (149) → Build: Kubernetes manifests for Raft (165).

## Ecosystem chapters (16 to 18)

These use third-party packages and live in a separate module,
`exercises/eco`, so the rest of the course needs nothing but the standard
library. The first eco exercise downloads the dependencies automatically.
Redis runs in-process (miniredis), so only chapter 18 needs anything running:

```sh
docker compose up -d postgres
```

See [exercises/eco/README.md](exercises/eco/README.md).

## Notes

- **Race detector.** Concurrency exercises run with `-race` when your machine
  supports it (cgo plus a C compiler; standard on macOS with Xcode tools and
  on Linux with gcc). Without it they still run, just without that safety net.
- **Windows.** Everything works except exercise 162, which sends itself an
  interrupt signal; use WSL for that one.
- **Stuck on a build exercise?** Run its tests directly while you work:
  `go test ./exercises/142_build_raft_cluster/ -run TestInitialElection -v`.

## Sources and further reading

Exercises borrow ideas, designs and occasionally names from these. Read them
after the matching chapter.

**Distributed systems:** Ongaro and Ousterhout, *In Search of an
Understandable Consensus Algorithm* (Raft, 2014) · MIT 6.5840 Distributed
Systems labs · etcd's `raft` package, `pkg/wait` and quorum code · hashicorp/raft ·
Kubernetes client-go workqueue and informers · Docker/containerd errdefs ·
Dean and Barroso, *The Tail at Scale* (2013) · Martin Kleppmann, *How to do
distributed locking* (2016) · Michael Nygard, *Release It!*

**Go concurrency:** Rob Pike, *Go Concurrency Patterns* (2012) and
*Concurrency is not Parallelism* · Sameer Ajmani, *Go Concurrency Patterns:
Pipelines and cancellation* (Go blog, 2014) · *Go Concurrency Patterns:
Context* (Go blog) · Bryan C. Mills, *Rethinking Classical Concurrency
Patterns* (GopherCon 2018) · Dave Cheney, *Curious Channels* and *Functional
options for friendly APIs* · Francesc Campoy, *Why are there nil channels in
Go?* · Russ Cox, *Hardware Memory Models* and *Programming Language Memory
Models* · The Go Memory Model

**AI systems:** Vaswani et al., *Attention Is All You Need* (2017) · Milakov
and Gimelshein, *Online normalizer calculation for softmax* (2018) · Dao et
al., *FlashAttention* (2022) · Kwon et al., *Efficient Memory Management for
Large Language Model Serving with PagedAttention* (2023) · Yu et al., *Orca*
(OSDI 2022) · Holtzman et al., *The Curious Case of Neural Text Degeneration*
(2019) · Sennrich et al., *Neural Machine Translation of Rare Words with
Subword Units* (2016) · Shazeer et al., *Outrageously Large Neural Networks*
(2017) · Leviathan et al., *Fast Inference from Transformers via Speculative
Decoding* (2023)

## For maintainers

Reference solutions and starter files are stored lightly scrambled in
`.sealed/` (to avoid accidental spoilers, not as security). `course.json` is
the generated manifest. To check that every starter fails and every solution
passes:

```sh
CHOCO_VERIFY_SERVICES=1 go run ./cmd/choco verify        # all (needs postgres for ch 18)
go run ./cmd/choco verify 87 142                          # just these
go test ./internal/...                                    # the runner's own tests
```

CI runs this on every push. The exercise sources (with blanks marked) and the
generator live on the `authoring` branch.
