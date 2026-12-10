package cmd_test

import (
	"errors"
	"strings"
	"testing"

	cmd "github.com/sgaunet/dsn/v3/internal/cmd"
)

func ptr(s string) *string { return &s }

func TestResolveDSN(t *testing.T) {
	t.Parallel()
	const (
		flagDSN = "pg://user:flag-s3cret@flaghost/db"
		envDSN  = "pg://user:env-s3cret@envhost/db"
	)
	tests := []struct {
		name       string
		d          *string           // value of --d, nil if not given
		env        map[string]string // environment
		wantValue  string
		wantSource string
		wantErr    bool
	}{
		{"--d only", ptr(flagDSN), nil, flagDSN, "--d", false},
		{"--d wins over $DSN", ptr(flagDSN), map[string]string{"DSN": envDSN}, flagDSN, "--d", false},
		{"--d given empty does not fall back to $DSN", ptr(""), map[string]string{"DSN": envDSN}, "", "", true},
		{"$DSN without --d", nil, map[string]string{"DSN": envDSN}, envDSN, "$DSN", false},
		{"empty $DSN", nil, map[string]string{"DSN": ""}, "", "", true},
		{"nothing given", nil, nil, "", "", true},
		{"other variables are ignored", nil, map[string]string{"DATABASE_URL": envDSN, "DB_URL": envDSN}, "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			getenv := func(key string) string { return tt.env[key] }
			value, source, err := cmd.ResolveDSN(tt.d, getenv)
			if tt.wantErr {
				if !errors.Is(err, cmd.ErrEmptyDSN) {
					t.Fatalf("ResolveDSN() error = %v, want ErrEmptyDSN", err)
				}
				if strings.Contains(err.Error(), "s3cret") {
					t.Errorf("error %q leaks the data source name", err)
				}
				if value != "" || source != "" {
					t.Errorf("ResolveDSN() = (%q, %q), want empty values on error", value, source)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolveDSN() error = %v, want nil", err)
			}
			if value != tt.wantValue {
				t.Errorf("ResolveDSN() value = %q, want %q", value, tt.wantValue)
			}
			if source != tt.wantSource {
				t.Errorf("ResolveDSN() source = %q, want %q", source, tt.wantSource)
			}
		})
	}
}
