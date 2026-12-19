package size

import (
	"errors"
	"testing"
)

func TestParseSize(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int64
		wantErr bool
	}{
		{name: "bytes", in: "42B", want: 42},
		{name: "kibibytes", in: "2KiB", want: 2048},
		{name: "mebibytes", in: "512MiB", want: 512 << 20},
		{name: "kilobytes", in: "10KB", want: 10_000},
		{name: "gigabytes are decimal", in: "3GB", want: «3_000_000_000¦???»},
		{name: "missing unit", in: "42", «wantErr: true¦???»},
		{name: "negative", in: "-1MiB", wantErr: true},
		{name: "empty", in: "", wantErr: true},
	}
	for _, tc := range tests {
		t.«Run(tc.name, func(t *testing.T) {¦???(tc.name, func(t *testing.T) {»
			got, err := ParseSize(tc.in)
			if tc.wantErr {
				if !errors.Is(err, ErrSyntax) {
					t.Fatalf("ParseSize(%q) error = %v, want ErrSyntax", tc.in, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.«Errorf¦???»("ParseSize(%q) = %d, %v; want %d", tc.in, got, err, tc.want)
			}
		})
	}
}
