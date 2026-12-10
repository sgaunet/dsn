package cmd_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	cmd "github.com/sgaunet/dsn/v3/internal/cmd"
)

// execute runs the command line args with the environment env, and returns what
// was written to stdout and stderr, and the exit code.
func execute(t *testing.T, env map[string]string, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := cmd.Run(args, &stdout, &stderr, func(key string) string { return env[key] })
	return stdout.String(), stderr.String(), code
}

// fullDSN has every component set.
const fullDSN = "pg://user:pass@myhost:5432/db?sslmode=disable"

func TestGetCommands(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		args []string
		want string
	}{
		{"scheme", nil, []string{"get", "scheme", "--d", fullDSN}, "pg\n"},
		{"user", nil, []string{"get", "user", "--d", fullDSN}, "user\n"},
		{"password", nil, []string{"get", "password", "--d", fullDSN}, "pass\n"},
		{"host", nil, []string{"get", "host", "--d", fullDSN}, "myhost\n"},
		{"port", nil, []string{"get", "port", "--d", fullDSN}, "5432\n"},
		{"dbname", nil, []string{"get", "dbname", "--d", fullDSN}, "db\n"},

		{"percent-encoded password is decoded", nil, []string{"get", "password", "--d", "pg://u:p%40ss@h/db"}, "p@ss\n"},
		{"password is printed as is", nil, []string{"get", "password", "--d", "pg://u:it's $(id)@h/db"}, "it's $(id)\n"},
		{"missing user", nil, []string{"get", "user", "--d", "pg://h/db"}, "\n"},
		{"missing password", nil, []string{"get", "password", "--d", "pg://u@h/db"}, "\n"},
		{"missing dbname", nil, []string{"get", "dbname", "--d", "pg://u@h"}, "\n"},

		{"host only: host", nil, []string{"get", "host", "--d", "myhost"}, "myhost\n"},
		{"host only: scheme", nil, []string{"get", "scheme", "--d", "myhost"}, "\n"},
		{"host only: port", nil, []string{"get", "port", "--d", "myhost"}, "\n"},
		{"host:port without scheme", nil, []string{"get", "port", "--d", "myhost:5432"}, "5432\n"},

		{"missing port", nil, []string{"get", "port", "--d", "pg://h/db"}, "\n"},
		{"--p for a missing port", nil, []string{"get", "port", "--d", "pg://h/db", "--p", "5432"}, "5432\n"},
		{"--p before --d", nil, []string{"get", "port", "--p", "5432", "--d", "pg://h/db"}, "5432\n"},
		{"--p does not override the port", nil, []string{"get", "port", "--d", "pg://h:6543/db", "--p", "5432"}, "6543\n"},

		{"$DSN without --d", map[string]string{"DSN": "pg://u@envhost/db"}, []string{"get", "host"}, "envhost\n"},
		{"--d overrides $DSN", map[string]string{"DSN": "pg://u@envhost/db"}, []string{"get", "host", "--d", "pg://u@flaghost/db"}, "flaghost\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := execute(t, tt.env, tt.args...)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
			}
			if stdout != tt.want {
				t.Errorf("stdout = %q, want %q", stdout, tt.want)
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want empty", stderr)
			}
		})
	}
}

// TestDSNErrors checks that every command that reads a data source name fails with
// exit code 1, prints the reason to stderr, prints nothing to stdout, and never
// leaks the password.
func TestDSNErrors(t *testing.T) {
	t.Parallel()
	commands := [][]string{
		{"get", "scheme"},
		{"get", "user"},
		{"get", "password"},
		{"get", "host"},
		{"get", "port"},
		{"get", "dbname"},
		{"setenv"},
	}
	tests := []struct {
		name    string
		env     map[string]string
		args    []string
		wantErr string
	}{
		{"invalid port", nil, []string{"--d", "pg://user:s3cret@host:54x2/db"}, "--d: invalid DSN format"},
		{"invalid host without scheme", nil, []string{"--d", "my host"}, "--d: invalid DSN format"},
		{"too long", nil, []string{"--d", "pg://user:s3cret@" + strings.Repeat("a", 9000) + "/db"}, "DSN too long"},
		{"nothing given", nil, nil, "data source name is empty"},
		{"empty --d does not fall back to $DSN", map[string]string{"DSN": "pg://user:s3cret@envhost/db"}, []string{"--d", ""}, "data source name is empty"},
		{"invalid $DSN", map[string]string{"DSN": "pg://user:s3cret@host:54x2/db"}, nil, "$DSN: invalid DSN format"},
	}
	for _, command := range commands {
		for _, tt := range tests {
			t.Run(strings.Join(command, " ")+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				args := append(append([]string{}, command...), tt.args...)
				stdout, stderr, code := execute(t, tt.env, args...)
				if code != 1 {
					t.Errorf("exit code = %d, want 1", code)
				}
				if stdout != "" {
					t.Errorf("stdout = %q, want empty", stdout)
				}
				if !strings.Contains(stderr, tt.wantErr) {
					t.Errorf("stderr = %q, want it to contain %q", stderr, tt.wantErr)
				}
				if strings.Contains(stderr, "s3cret") {
					t.Errorf("stderr %q leaks the password", stderr)
				}
			})
		}
	}
}

func TestSetenv(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		args []string
		want string
	}{
		{
			name: "with prefix",
			args: []string{"setenv", "--d", fullDSN, "--pr", "DB_"},
			want: "export DB_SCHEME='pg'\n" +
				"export DB_DBNAME='db'\n" +
				"export DB_HOST='myhost'\n" +
				"export DB_PORT='5432'\n" +
				"export DB_USER='user'\n" +
				"export DB_PASSWORD='pass'\n",
		},
		{
			name: "without prefix, empty values, --p for a missing port",
			args: []string{"setenv", "--d", "pg://h/db", "--p", "5432"},
			want: "export SCHEME='pg'\n" +
				"export DBNAME='db'\n" +
				"export HOST='h'\n" +
				"export PORT='5432'\n" +
				"export USER=''\n" +
				"export PASSWORD=''\n",
		},
		{
			name: "--p does not override the port",
			args: []string{"setenv", "--d", "pg://h:6543/db", "--p", "5432", "--pr", "_"},
			want: "export _SCHEME='pg'\n" +
				"export _DBNAME='db'\n" +
				"export _HOST='h'\n" +
				"export _PORT='6543'\n" +
				"export _USER=''\n" +
				"export _PASSWORD=''\n",
		},
		{
			name: "values are single-quoted",
			args: []string{"setenv", "--d", "pg://u:it's;$(id)@h/db", "--pr", "DB_"},
			want: "export DB_SCHEME='pg'\n" +
				"export DB_DBNAME='db'\n" +
				"export DB_HOST='h'\n" +
				"export DB_PORT=''\n" +
				"export DB_USER='u'\n" +
				`export DB_PASSWORD='it'\''s;$(id)'` + "\n",
		},
		{
			name: "$DSN without --d",
			env:  map[string]string{"DSN": "pg://u:pw@envhost:5432/envdb"},
			args: []string{"setenv", "--pr", "DB_"},
			want: "export DB_SCHEME='pg'\n" +
				"export DB_DBNAME='envdb'\n" +
				"export DB_HOST='envhost'\n" +
				"export DB_PORT='5432'\n" +
				"export DB_USER='u'\n" +
				"export DB_PASSWORD='pw'\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := execute(t, tt.env, tt.args...)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
			}
			if stdout != tt.want {
				t.Errorf("stdout =\n%s\nwant\n%s", stdout, tt.want)
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestSetenvErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		args     []string
		wantErrs []string
	}{
		{"prefix with a command separator", []string{"--d", fullDSN, "--pr", "DB;id"}, []string{"invalid prefix"}},
		{"prefix starting with a digit", []string{"--d", fullDSN, "--pr", "1DB"}, []string{"invalid prefix"}},
		{"prefix with a dash", []string{"--d", fullDSN, "--pr", "DB-"}, []string{"invalid prefix"}},
		{"prefix is checked before the DSN", []string{"--pr", "DB;id"}, []string{"invalid prefix"}},
		{"NUL byte in password", []string{"--d", "pg://user:s3cr%00t@h/db", "--pr", "DB_"}, []string{"DB_PASSWORD", "NUL byte"}},
		{"NUL byte in dbname", []string{"--d", "pg://user:pw@h/s3cr%00t", "--pr", "DB_"}, []string{"DB_DBNAME", "NUL byte"}},
		{"NUL byte without prefix", []string{"--d", "pg://user:s3cr%00t@h/db"}, []string{"PASSWORD", "NUL byte"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := execute(t, nil, append([]string{"setenv"}, tt.args...)...)
			if code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			for _, want := range tt.wantErrs {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want it to contain %q", stderr, want)
				}
			}
			if strings.Contains(stderr, "s3cr") {
				t.Errorf("stderr %q leaks the value", stderr)
			}
		})
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()
	stdout, stderr, code := execute(t, nil, "version")
	if code != 0 || stdout != "development\n" || stderr != "" {
		t.Errorf("version = (%q, %q, %d), want (%q, \"\", 0)", stdout, stderr, code, "development\n")
	}
}

// TestHelp checks that the help goes to stdout with exit code 0.
func TestHelp(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		args       []string
		wantOutput []string
	}{
		{"no arguments", nil, []string{"Usage:", "Available Commands:"}},
		{"--help", []string{"--help"}, []string{"Usage:", "setenv", "version"}},
		{"get without subcommand", []string{"get"}, []string{"please select a subcommand\n", "Available Commands:", "dbname"}},
		{"get port --help", []string{"get", "port", "--help"}, []string{"--p string", "--d string"}},
		{"setenv --help", []string{"setenv", "--help"}, []string{"--pr string", "--p string", "--d string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := execute(t, nil, tt.args...)
			if code != 0 {
				t.Errorf("exit code = %d, want 0 (stderr: %q)", code, stderr)
			}
			for _, want := range tt.wantOutput {
				if !strings.Contains(stdout, want) {
					t.Errorf("stdout = %q, want it to contain %q", stdout, want)
				}
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want empty", stderr)
			}
		})
	}
}

// TestUsageErrors checks that cobra's own errors go to stderr, with the usage or a
// pointer to the help, and that nothing goes to stdout.
func TestUsageErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		args     []string
		wantErrs []string
	}{
		{"unknown command", []string{"foo"}, []string{`Error: unknown command "foo" for "dsn"`, "Run 'dsn --help' for usage."}},
		{"unknown flag", []string{"get", "host", "--d", fullDSN, "--x"}, []string{"Error: unknown flag: --x", "Usage:\n  dsn get host [flags]"}},
		{"flag without value", []string{"get", "host", "--d"}, []string{"Error: flag needs an argument: --d", "Usage:"}},
		{"--pr is not a get flag", []string{"get", "host", "--d", fullDSN, "--pr", "DB_"}, []string{"Error: unknown flag: --pr"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, code := execute(t, nil, tt.args...)
			if code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			for _, want := range tt.wantErrs {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want it to contain %q", stderr, want)
				}
			}
		})
	}
}

// errWriter is an io.Writer that always fails, like a closed stdout.
type errWriter struct{}

var errWrite = errors.New("write failed")

func (errWriter) Write([]byte) (int, error) { return 0, errWrite }

// TestWriteError checks that a command fails with exit code 1 if stdout cannot be
// written.
func TestWriteError(t *testing.T) {
	t.Parallel()
	tests := [][]string{
		{"get"},
		{"get", "host", "--d", fullDSN},
		{"setenv", "--d", fullDSN},
		{"version"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			code := cmd.Run(args, errWriter{}, &stderr, func(string) string { return "" })
			if code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if !strings.Contains(stderr.String(), "writing output: write failed") {
				t.Errorf("stderr = %q, want the write error", stderr.String())
			}
		})
	}
}

// TestRunsDoNotShareState checks that the flags of a run do not leak into the next
// one, as they did when the commands were package globals.
func TestRunsDoNotShareState(t *testing.T) {
	t.Parallel()
	if _, stderr, code := execute(t, nil, "setenv", "--d", "pg://u@flaghost/db", "--p", "5432", "--pr", "DB_"); code != 0 {
		t.Fatalf("first run failed: %q", stderr)
	}

	stdout, stderr, code := execute(t, nil, "get", "host")
	if code != 1 || !strings.Contains(stderr, "data source name is empty") {
		t.Errorf("get host without --d = (%q, %q, %d), want the empty DSN error", stdout, stderr, code)
	}

	stdout, _, code = execute(t, nil, "setenv", "--d", "pg://u@h/db")
	if code != 0 || !strings.Contains(stdout, "export PORT=''\n") || strings.Contains(stdout, "DB_") {
		t.Errorf("setenv reused --p or --pr of the previous run:\n%s", stdout)
	}
}
