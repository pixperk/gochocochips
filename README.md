# gochocochips authoring branch

**Spoiler warning:** this branch contains the solution to every exercise.
If you are doing the course, stay on `main`.

This is where exercises are written. Each `ex/NNN_slug/` directory holds:

- the source files, with blanks marked inline:
  - `«answer»`: the learner sees `???`
  - `«answer¦placeholder»`: the learner sees `placeholder` (used for logic
    bugs that compile, and for whole-file stubs in build exercises)
- `meta.json`: title, chapter, kind (`fix` or `build`), mode (`run` compares
  stdout, `test` runs `go test`), hints (2 or 3, getting more specific),
  and optional `race`, `timeout`, `requires`, `module` (`eco`), `raft`.

`gen.py` turns them into the learner-facing repo:

```sh
python3 gen.py ../gochocochips            # regenerate everything
python3 gen.py ../gochocochips 074 130    # only recompute these (faster)
cd ../gochocochips && go run ./cmd/choco verify 074 130
```

It writes starters into `exercises/`, runs each solution twice to capture
the expected output (and to catch nondeterminism), seals starter and
solution files into `.sealed/`, and rebuilds `course.json`. It refuses
files containing long dashes, exercises without blanks, and fewer than two
hints.

Ecosystem exercises (`"module": "eco"`) run inside `exercises/eco`. With
normal internet access nothing special is needed. `eco-local.mod` is only
for build environments where the Go module proxy is blocked: it maps the
dependencies to their GitHub mirrors. Set `CHOCO_USE_LOCAL_MOD=1` to make
gen.py use it, and `CHOCO_ECO_GOFLAGS=-modfile=$PWD/eco-local.mod` for
`choco verify`.

Style rules for exercise text: friendly, concrete, open with the problem,
use real systems (etcd, Kubernetes, Docker, vLLM...) as examples, credit
papers and blog posts, and no long dashes.
