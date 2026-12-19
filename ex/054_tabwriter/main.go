// `kubectl get pods` prints those neat aligned columns with
// text/tabwriter from the standard library. You write cells separated by
// tabs, and the writer pads them when you Flush.
//
//	w := tabwriter.NewWriter(os.Stdout, minwidth, tabwidth, padding, padchar, flags)
//	fmt.Fprintln(w, "NAME\tREADY\tSTATUS")
//	w.Flush()   // nothing is printed until Flush!
//
// kubectl uses NewWriter(out, 0, 8, 3, ' ', 0) roughly. We also format
// ages the way kubectl does: 45s, 12m, 3h, 5d.
package main

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

type pod struct {
	name, status   string
	ready, total   int
	restarts       int
	age            time.Duration
}

func humanAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", «int(d.Hours()/24)¦???»)
}

func main() {
	pods := []pod{
		{"chocodb-0", "Running", 1, 1, 0, 5*24*time.Hour + time.Hour},
		{"chocodb-1", "Running", 1, 1, 2, 3 * time.Hour},
		{"chocodb-2", "CrashLoopBackOff", 0, 1, 14, 12 * time.Minute},
		{"migrate-x7k2", "Completed", 0, 1, 0, 45 * time.Second},
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 8, 3, ' ', 0)
	fmt.Fprintln(w, "NAME\tREADY\tSTATUS\tRESTARTS\tAGE")
	for _, p := range pods {
		fmt.Fprintf(w, "%s\t%d/%d\t%s\t%d\t%s\n", p.name, p.ready, p.total, p.status, p.restarts, «humanAge(p.age)¦???»)
	}
	«w.Flush()¦// ???»
}
