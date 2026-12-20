// bufio wraps readers and writers with a buffer, so you make a few big
// system calls instead of millions of tiny ones.
//
//	sc := bufio.NewScanner(r)      // read line by line
//	for sc.Scan() { line := sc.Text() }
//	if err := sc.Err(); err != nil { ... }   // ALWAYS check after the loop
//
//	w := bufio.NewWriter(os.Stdout)
//	defer w.Flush()                // nothing reaches the output until Flush!
//
// The trap: Scanner refuses lines longer than 64 KiB by default. Scan()
// just returns false and Err() says "token too long". Real logs contain
// monster lines (a stack trace, a giant JSON blob), and a program that
// forgets to check Err silently stops reading halfway. Raise the limit
// with sc.Buffer.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func countLevels(log string) (map[string]int, int, error) {
	sc := bufio.NewScanner(strings.NewReader(log))
	«sc.Buffer(make([]byte, 0, 64*1024), 1<<20)¦// ???» // allow lines up to 1 MiB
	counts := map[string]int{}
	lines := 0
	for sc.Scan() {
		lines++
		for _, f := range strings.Fields(sc.Text()) {
			if lvl, ok := strings.CutPrefix(f, "level="); ok {
				counts[lvl]++
			}
		}
	}
	return counts, lines, «sc.Err()¦nil»
}

func main() {
	huge := "level=error msg=" + strings.Repeat("x", 200_000) // a 200 KB line
	log := strings.Join([]string{
		"level=info msg=started",
		"level=warn msg=slow",
		huge,
		"level=error msg=again",
		"level=info msg=done",
	}, "\n")

	counts, lines, err := countLevels(log)
	w := bufio.NewWriter(os.Stdout)
	fmt.Fprintf(w, "lines=%d err=%v\n", lines, err)
	for _, lvl := range []string{"info", "warn", "error"} {
		fmt.Fprintf(w, "%s: %d\n", lvl, counts[lvl])
	}
	«w.Flush()¦// ???»
}
