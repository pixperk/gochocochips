// The time package, with its famous layout: instead of %Y-%m-%d, you write
// the reference time Mon Jan 2 15:04:05 MST 2006 in the shape you want.
// (1 2 3 4 5 6 7: month 1, day 2, hour 3 pm, minute 4, second 5, year 6, zone -7.)
//
//	t.Format("2006-01-02")       time.Parse(time.RFC3339, s)
//	d := 90 * time.Second        d.Minutes(), d.Round(time.Minute)
//	t.Add(d), t.Sub(u), t.Before(u), t.Truncate(time.Hour)
//
// We check TLS certificates for expiry, like cert-manager or kubeadm's
// "kubeadm certs check-expiration". Never call time.Now() in logic you want
// to test; pass "now" in.
package main

import (
	"fmt"
	"time"
)

type cert struct {
	name     string
	notAfter string // RFC 3339
}

func main() {
	now := time.Date(2026, 12, 19, 21, 0, 0, 0, time.UTC)
	certs := []cert{
		{"apiserver", "2027-03-01T00:00:00Z"},
		{"etcd-peer", "2026-12-25T09:30:00Z"},
		{"front-proxy", "2026-12-01T00:00:00Z"},
	}
	for _, c := range certs {
		exp, err := time.Parse(«time.RFC3339¦"???"», c.notAfter)
		if err != nil {
			fmt.Println(c.name, "bad date:", err)
			continue
		}
		left := «exp.Sub(now)¦???»
		days := int(left.Hours() / 24)
		status := "ok"
		switch {
		case left <= 0:
			status = "EXPIRED"
		case left < 30*24*time.Hour:
			status = "renew soon"
		}
		fmt.Printf("%-12s %s %4dd %s\n", c.name, exp.Format(«"2006-01-02"¦"YYYY-MM-DD"»), days, status)
	}

	d := 2*time.Hour + 17*time.Minute + 31*time.Second
	fmt.Println(d, d.Round(time.Hour), d.Truncate(time.Minute))
	fmt.Println(now.Add(36 * time.Hour).Weekday())
}
