package cmd_test

import (
	"os/exec"
	"testing"

	cmd "github.com/sgaunet/dsn/v3/internal/cmd"
)

func TestShellQuote(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", `''`},
		{"plain", "abc", `'abc'`},
		{"single quote inside", "it's", `'it'\''s'`},
		{"single quote alone", "'", `''\'''`},
		{"newline", "a\nb", "'a\nb'"},
		{"command separator", "a;echo INJECTED", `'a;echo INJECTED'`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := cmd.ShellQuote(tt.in); got != tt.want {
				t.Errorf("ShellQuote(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestShellQuoteRoundTrip checks that a POSIX shell reads back the exact value
// after eval, and that nothing in the value is run.
func TestShellQuoteRoundTrip(t *testing.T) {
	t.Parallel()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not found")
	}
	values := []string{
		"",
		"'",
		"''",
		"a\nb",
		"trailing newline\n",
		"$(id)",
		"`id`",
		`a"b`,
		`a\b`,
		"$HOME",
		"*",
		"a  b",
		"a;echo INJECTED",
	}
	for _, v := range values {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			out, err := exec.Command(sh, "-c", `eval "v=$1"; printf %s "$v"`, "sh", cmd.ShellQuote(v)).Output()
			if err != nil {
				t.Fatalf("sh failed for %q: %v", v, err)
			}
			if string(out) != v {
				t.Errorf("round trip of %q gave %q", v, string(out))
			}
		})
	}
}
