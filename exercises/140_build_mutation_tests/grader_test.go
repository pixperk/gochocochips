package mutation

// The grader. Do not edit: it holds the correct ParseSize and the mutants.

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"testing"
)

var ErrSyntax = errors.New("invalid size")

type unit struct {
	suffix string
	mult   int64
}

var units = []unit{
	{"KiB", 1 << 10}, {"MiB", 1 << 20}, {"GiB", 1 << 30},
	{"KB", 1e3}, {"MB", 1e6}, {"GB", 1e9}, {"B", 1},
}

type knobs struct {
	units        []unit
	foldCase     bool
	allowSign    bool
	noOverflow   bool
	unitOptional bool
	emptyNumOK   bool
	trimSpace    bool
	errValue     int64
	plainErr     bool
	allowFrac    bool
}

func makeParse(k knobs) func(string) (int64, error) {
	if k.units == nil {
		k.units = units
	}
	fail := func() (int64, error) {
		if k.plainErr {
			return k.errValue, errors.New("bad size")
		}
		return k.errValue, ErrSyntax
	}
	return func(s string) (int64, error) {
		if k.trimSpace {
			s = strings.TrimSpace(strings.ReplaceAll(s, " ", ""))
		}
		for _, u := range k.units {
			var num string
			var ok bool
			if k.foldCase {
				if len(s) >= len(u.suffix) && strings.EqualFold(s[len(s)-len(u.suffix):], u.suffix) {
					num, ok = s[:len(s)-len(u.suffix)], true
				}
			} else {
				num, ok = strings.CutSuffix(s, u.suffix)
			}
			if !ok {
				continue
			}
			if num == "" {
				if k.emptyNumOK {
					return 0, nil
				}
				return fail()
			}
			if k.allowFrac && strings.Contains(num, ".") {
				f, err := strconv.ParseFloat(num, 64)
				if err != nil {
					return fail()
				}
				return int64(f * float64(u.mult)), nil
			}
			if !k.allowSign && (num[0] == '-' || num[0] == '+') {
				return fail()
			}
			n, err := strconv.ParseInt(num, 10, 64)
			if err != nil {
				return fail()
			}
			hi, lo := bits.Mul64(uint64(abs(n)), uint64(u.mult))
			if !k.noOverflow && (hi != 0 || lo > math.MaxInt64) {
				return fail()
			}
			return n * u.mult, nil
		}
		if k.unitOptional {
			if n, err := strconv.ParseInt(s, 10, 64); err == nil && n >= 0 {
				return n, nil
			}
		}
		return fail()
	}
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func withUnit(suffix string, mult int64) []unit {
	out := make([]unit, len(units))
	copy(out, units)
	for i := range out {
		if out[i].suffix == suffix {
			out[i].mult = mult
		}
	}
	return out
}

type recorder struct{ errs []string }

func (r *recorder) Errorf(format string, args ...any) { r.errs = append(r.errs, fmt.Sprintf(format, args...)) }
func (r *recorder) Helper()                           {}

func run(parse func(string) (int64, error)) (r *recorder, panicked any) {
	r = &recorder{}
	defer func() { panicked = recover() }()
	CheckParseSize(r, parse)
	return r, nil
}

func TestMutationScore(t *testing.T) {
	t.Run("correct implementation passes", func(t *testing.T) {
		r, p := run(makeParse(knobs{}))
		if p != nil {
			t.Fatalf("your suite panicked: %v", p)
		}
		if len(r.errs) > 0 {
			t.Fatalf("your suite complains about the CORRECT implementation (re-read the spec):\n  %s", strings.Join(r.errs, "\n  "))
		}
	})
	mutants := []struct {
		name string
		k    knobs
	}{
		{"KiB is 1000", knobs{units: withUnit("KiB", 1000)}},
		{"MiB is 1000000", knobs{units: withUnit("MiB", 1e6)}},
		{"GiB is 1000^3", knobs{units: withUnit("GiB", 1e9)}},
		{"KB is 1024", knobs{units: withUnit("KB", 1024)}},
		{"GB is 1024^3", knobs{units: withUnit("GB", 1<<30)}},
		{"B is 8 (bits!)", knobs{units: withUnit("B", 8)}},
		{"units are case insensitive", knobs{foldCase: true}},
		{"accepts signs", knobs{allowSign: true}},
		{"no overflow check", knobs{noOverflow: true}},
		{"unit optional", knobs{unitOptional: true}},
		{"empty number is zero", knobs{emptyNumOK: true}},
		{"ignores spaces", knobs{trimSpace: true}},
		{"returns -1 on error", knobs{errValue: -1}},
		{"error is not ErrSyntax", knobs{plainErr: true}},
		{"accepts fractions", knobs{allowFrac: true}},
	}
	for _, m := range mutants {
		t.Run("catches: "+m.name, func(t *testing.T) {
			r, p := run(makeParse(m.k))
			if p == nil && len(r.errs) == 0 {
				t.Fatalf("mutant survived: a ParseSize where %s passes your whole suite", m.name)
			}
		})
	}
}
