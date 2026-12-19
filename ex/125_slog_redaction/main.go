// Secrets end up in logs more often than anywhere else: a struct printed
// with %+v, a request dumped while debugging, an error that echoes a
// connection string with the password in it.
//
// log/slog (Go 1.21) has a hook for this: a type that implements
// slog.LogValuer decides how it is logged. Make secrets a TYPE, and the
// type redacts itself everywhere, forever:
//
//	type Secret string
//	func (Secret) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }
//
// Add a String method too, so fmt.Println and %v are covered as well.
package main

import (
	"fmt"
	"log/slog"
	"os"
)

type Secret string

func (Secret) «LogValue() slog.Value¦???» { return slog.StringValue("[REDACTED]") }
func (s Secret) String() string        { return «"[REDACTED]"¦string(s)» }

// Reveal is the one deliberate way to get the value out. Easy to grep for in review.
func (s Secret) Reveal() string { return string(s) }

type DBConfig struct {
	Host     string
	User     string
	Password Secret
}

func main() {
	// A JSON logger without timestamps so the output is reproducible.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}))
	cfg := DBConfig{Host: "db.internal:5432", User: "choco", Password: "hunter2"}
	logger.Info("connecting", "host", cfg.Host, "user", cfg.User, "password", cfg.Password)
	logger.Warn("auth failed", slog.Any("token", Secret("eyJhbGciOi.payload.sig")))
	fmt.Printf("%+v\n", cfg)
	fmt.Println("actual length:", len(cfg.Password.Reveal()))
}
