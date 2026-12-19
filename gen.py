#!/usr/bin/env python3
"""gochocochips authoring tool.

Source exercises live in ex/NNN_slug/. Inside source files, blanks are marked:

    «answer»              learner sees ???
    «answer¦placeholder»  learner sees placeholder

Files with no markers are copied as-is. meta.json describes the exercise.
Run:  python3 gen.py /path/to/gochocochips
"""
import json, os, re, shutil, subprocess, sys, zlib, hashlib

HERE = os.path.dirname(os.path.abspath(__file__))
MARK = re.compile(r"«(.*?)»", re.S)

def split(text):
    def starter(m):
        body = m.group(1)
        return body.split("¦", 1)[1] if "¦" in body else "???"
    def solution(m):
        return m.group(1).split("¦", 1)[0]
    return MARK.sub(starter, text), MARK.sub(solution, text)

def seal(ex_id, obj):
    raw = zlib.compress(json.dumps(obj, sort_keys=True).encode(), 9)
    key = hashlib.sha256(("gochocochips/" + ex_id).encode()).digest()
    return bytes(b ^ key[i % len(key)] for i, b in enumerate(raw))

def run_solution(repo, module_dir, slug, files, env, timeout):
    d = os.path.join(module_dir, "_choco_gen", slug)
    shutil.rmtree(d, ignore_errors=True)
    os.makedirs(d)
    for n, c in files.items():
        open(os.path.join(d, n), "w").write(c)
    try:
        outs = []
        for _ in range(2):
            p = subprocess.run(["go", "run", "."], cwd=d, env=env, capture_output=True, text=True, timeout=timeout)
            if p.returncode != 0:
                sys.exit(f"[{slug}] solution exited {p.returncode}\nstdout:\n{p.stdout}\nstderr:\n{p.stderr}")
            outs.append(p.stdout)
        if outs[0] != outs[1]:
            sys.exit(f"[{slug}] output is not deterministic:\n{outs[0]}\n---\n{outs[1]}")
        return outs[0]
    finally:
        shutil.rmtree(d, ignore_errors=True)

def main():
    repo = os.path.abspath(sys.argv[1])
    only = set(sys.argv[2:])
    chapters = json.load(open(os.path.join(HERE, "chapters.json")))
    chap_ids = {c["id"] for c in chapters}
    old = {}
    cj = os.path.join(repo, "course.json")
    if only and os.path.exists(cj):
        old = {e["id"]: e for e in json.load(open(cj))["exercises"]}

    root_env = dict(os.environ, GOTOOLCHAIN="local", GOFLAGS="")
    eco_env = dict(root_env)
    local_mod = os.path.join(HERE, "eco-local.mod")
    if os.path.exists(local_mod) and os.environ.get("CHOCO_USE_LOCAL_MOD"):
        # Only for sandboxes where the module proxy is blocked.
        eco_env.update(GOFLAGS="-modfile=" + local_mod, GOPROXY="direct", GOSUMDB="off")
    exercises = []
    slugs = sorted(s for s in os.listdir(os.path.join(HERE, "ex")) if re.match(r"^\d{3}_", s))
    seen = set()
    for slug in slugs:
        ex_id = slug[:3]
        if ex_id in seen:
            sys.exit(f"duplicate id {ex_id}")
        seen.add(ex_id)
        src = os.path.join(HERE, "ex", slug)
        meta = json.load(open(os.path.join(src, "meta.json")))
        module = meta.get("module", "root")
        rel_dir = f"exercises/eco/{slug}" if module == "eco" else f"exercises/{slug}"
        if meta["chapter"] not in chap_ids:
            sys.exit(f"[{slug}] unknown chapter {meta['chapter']}")
        starter, solution, changed = {}, {}, {}
        for name in sorted(os.listdir(src)):
            if name == "meta.json":
                continue
            text = open(os.path.join(src, name)).read()
            for bad in ("—", "–"):
                if bad in text:
                    sys.exit(f"[{slug}/{name}] contains a dash character {bad!r}; use plain words or a hyphen")
            s, sol = split(text)
            if "«" in s or "»" in s or "¦" in sol:
                sys.exit(f"[{slug}/{name}] unbalanced marker")
            starter[name] = s
            solution[name] = sol
            if s != sol:
                changed[name] = sol
        for h in meta.get("hints", []):
            if "—" in h or "–" in h:
                sys.exit(f"[{slug}] hint contains a long dash")
        if not changed:
            sys.exit(f"[{slug}] no blanks: starter equals solution")
        kind = meta.get("kind", "fix")
        if kind == "build" and "README.md" not in starter:
            sys.exit(f"[{slug}] build exercise needs README.md")
        mode = meta.get("mode", "run")
        entry = {
            "id": ex_id, "slug": slug, "dir": rel_dir, "title": meta["title"],
            "chapter": meta["chapter"], "kind": kind, "mode": mode,
            "race": meta.get("race", False), "timeout": meta.get("timeout", 30),
            "requires": meta.get("requires", []), "module": module,
            "raft": meta.get("raft", False), "hints": meta.get("hints", []), "expected": "",
        }
        if len(entry["hints"]) < 2:
            sys.exit(f"[{slug}] give at least 2 hints")
        if only and slug not in only and ex_id not in only and ex_id in old:
            entry["expected"] = old[ex_id]["expected"]
        elif mode == "run":
            mdir = os.path.join(repo, "exercises", "eco") if module == "eco" else repo
            entry["expected"] = run_solution(repo, mdir, slug, solution,
                                             eco_env if module == "eco" else root_env,
                                             meta.get("timeout", 30) + 60)
        dst = os.path.join(repo, rel_dir)
        shutil.rmtree(dst, ignore_errors=True)
        os.makedirs(dst)
        for n, c in starter.items():
            open(os.path.join(dst, n), "w").write(c)
        os.makedirs(os.path.join(repo, ".sealed"), exist_ok=True)
        open(os.path.join(repo, ".sealed", ex_id + ".choco"), "wb").write(
            seal(ex_id, {"starter": starter, "solution": changed}))
        exercises.append(entry)
        print("gen", slug)

    # remove stale exercise dirs
    keep = {e["dir"] for e in exercises}
    for base in ("exercises", "exercises/eco"):
        b = os.path.join(repo, base)
        if not os.path.isdir(b):
            continue
        for d in os.listdir(b):
            if re.match(r"^\d{3}_", d) and f"{base}/{d}" not in keep:
                shutil.rmtree(os.path.join(b, d))
                print("removed stale", d)
    course = {"version": 1, "chapters": chapters, "exercises": exercises}
    json.dump(course, open(cj, "w"), indent=1, ensure_ascii=False)
    open(cj, "a").write("\n")
    print(f"{len(exercises)} exercises")

if __name__ == "__main__":
    main()
