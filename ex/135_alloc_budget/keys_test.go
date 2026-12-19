package keys

import (
	"slices"
	"testing"
)

func TestRevisionKey(t *testing.T) {
	if got := RevisionKey("default", "web", 42); got != "default/web@42" {
		t.Fatalf("got %q", got)
	}
	if got := RevisionKey("kube-system", "coredns", -7); got != "kube-system/coredns@-7" {
		t.Fatalf("got %q", got)
	}
}

func TestRevisionKeyAllocs(t *testing.T) {
	n := testing.AllocsPerRun(200, func() { _ = RevisionKey("default", "web", 1234567) })
	if n > 1 {
		t.Fatalf("RevisionKey allocates %.0f times per call, budget is 1", n)
	}
}

func TestPrefixed(t *testing.T) {
	got := Prefixed("/registry/pods/", []string{"a", "b"})
	if !slices.Equal(got, []string{"/registry/pods/a", "/registry/pods/b"}) {
		t.Fatalf("got %v", got)
	}
}

func TestPrefixedAllocs(t *testing.T) {
	names := make([]string, 64)
	for i := range names {
		names[i] = "x"
	}
	// One allocation for the slice plus one per concatenated string is
	// unavoidable; the slice itself must not grow repeatedly.
	n := testing.AllocsPerRun(100, func() { _ = Prefixed("p/", names) })
	if n > float64(len(names))+1 {
		t.Fatalf("Prefixed allocates %.0f times for %d names, budget is %d (preallocate the slice)", n, len(names), len(names)+1)
	}
}

func BenchmarkRevisionKey(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = RevisionKey("default", "web", int64(i))
	}
}
