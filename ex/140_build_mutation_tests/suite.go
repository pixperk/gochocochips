«package mutation

import (
	"errors"
	"math"
	"strconv"
)

// T is the subset of *testing.T the suite uses.
type T interface {
	Errorf(format string, args ...any)
	Helper()
}

// CheckParseSize reports every way parse violates the specification.
func CheckParseSize(t T, parse func(string) (int64, error)) {
	t.Helper()
	ok := map[string]int64{
		"0B": 0, "1B": 1, "7KiB": 7 << 10, "3MiB": 3 << 20, "2GiB": 2 << 30,
		"7KB": 7000, "3MB": 3_000_000, "2GB": 2_000_000_000,
		strconv.FormatInt(math.MaxInt64, 10) + "B": math.MaxInt64,
		"8589934591GiB": 8589934591 << 30,
	}
	for in, want := range ok {
		got, err := parse(in)
		if err != nil || got != want {
			t.Errorf("parse(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	bad := []string{
		"", "42", "MiB", "B", "-5MiB", "+5MiB", "5 MiB", " 5MiB", "5MiB ", "1.5GiB",
		"5mib", "5kb", "5gb", "5Mib", "5MIB",
		"9223372036854775808B", "8589934592GiB", "9223372036854776KB", "99999999999999999999GB",
	}
	for _, in := range bad {
		got, err := parse(in)
		if !errors.Is(err, ErrSyntax) || got != 0 {
			t.Errorf("parse(%q) = %d, %v; want 0 and ErrSyntax", in, got, err)
		}
	}
}
¦package mutation

// Read README.md, then write CheckParseSize here.
»
