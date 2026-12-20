package errdefs

import (
	"errors"
	"fmt"
	"testing"
)

var errNoSuchImage = errors.New("no such image: nginx:9")

func TestErrdefs(t *testing.T) {
	t.Run("message is preserved", func(t *testing.T) {
		if got := NotFound(errNoSuchImage).Error(); got != errNoSuchImage.Error() {
			t.Fatalf("Error() = %q, want %q", got, errNoSuchImage.Error())
		}
	})
	t.Run("nil in, nil out", func(t *testing.T) {
		if NotFound(nil) != nil || InvalidParameter(nil) != nil || Unavailable(nil) != nil {
			t.Fatal("wrapping nil must return a nil error interface")
		}
	})
	t.Run("errors.Is sees the original", func(t *testing.T) {
		if !errors.Is(NotFound(errNoSuchImage), errNoSuchImage) {
			t.Fatal("errors.Is(NotFound(e), e) is false; does your type have Unwrap?")
		}
	})
	t.Run("checkers", func(t *testing.T) {
		if !IsNotFound(NotFound(errNoSuchImage)) || IsNotFound(errNoSuchImage) {
			t.Error("IsNotFound wrong")
		}
		if !IsInvalidParameter(InvalidParameter(errors.New("x"))) {
			t.Error("IsInvalidParameter wrong")
		}
		if !IsUnavailable(Unavailable(errors.New("x"))) || IsUnavailable(NotFound(errors.New("x"))) {
			t.Error("IsUnavailable wrong")
		}
	})
	t.Run("works through extra wrapping", func(t *testing.T) {
		err := fmt.Errorf("start container: %w", NotFound(errNoSuchImage))
		err = fmt.Errorf("api: %w", err)
		if !IsNotFound(err) {
			t.Fatal("IsNotFound must look through fmt.Errorf %w layers")
		}
	})
	t.Run("marker interfaces", func(t *testing.T) {
		var _ ErrNotFound = NotFound(errNoSuchImage).(ErrNotFound)
		var _ ErrInvalidParameter = InvalidParameter(errNoSuchImage).(ErrInvalidParameter)
		var _ ErrUnavailable = Unavailable(errNoSuchImage).(ErrUnavailable)
	})
	t.Run("http status", func(t *testing.T) {
		cases := []struct {
			err  error
			want int
		}{
			{nil, 200},
			{NotFound(errNoSuchImage), 404},
			{fmt.Errorf("w: %w", InvalidParameter(errors.New("bad"))), 400},
			{Unavailable(errors.New("busy")), 503},
			{errors.New("plain"), 500},
		}
		for _, c := range cases {
			if got := HTTPStatus(c.err); got != c.want {
				t.Errorf("HTTPStatus(%v) = %d, want %d", c.err, got, c.want)
			}
		}
	})
	t.Run("retryable", func(t *testing.T) {
		if !Retryable(fmt.Errorf("x: %w", Unavailable(errors.New("busy")))) {
			t.Error("unavailable errors should be retryable")
		}
		if Retryable(NotFound(errNoSuchImage)) || Retryable(errors.New("x")) || Retryable(nil) {
			t.Error("only unavailable errors are retryable")
		}
	})
}
