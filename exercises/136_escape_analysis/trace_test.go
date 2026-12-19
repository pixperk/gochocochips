package trace

import (
	"bytes"
	"strings"
	"testing"
)

func TestApplyBatch(t *testing.T) {
	if got := applyBatch(1000, 50, 7); got != 1049 {
		t.Fatalf("applyBatch = %d, want 1049", got)
	}
}

func TestDisabledPathAllocatesNothing(t *testing.T) {
	debugEnabled = false
	n := testing.AllocsPerRun(100, func() { applyBatch(1000, 50, 7) })
	if n != 0 {
		t.Fatalf("applyBatch allocates %.0f times per call with debugging off, want 0", n)
	}
}

func TestEnabledStillLogs(t *testing.T) {
	var buf bytes.Buffer
	debugEnabled, out = true, &buf
	defer func() { debugEnabled, out = false, nil }()
	applyBatch(1000, 2, 7)
	if !strings.Contains(buf.String(), "applied index=1001 term=7") {
		t.Fatalf("with debugging on, logs must still be written; got %q", buf.String())
	}
}
