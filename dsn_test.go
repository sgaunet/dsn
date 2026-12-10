package dsn_test

import (
	"errors"
	"maps"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/sgaunet/dsn/v3"
)

func FuzzGetHost(f *testing.F) {
	testcases := []string{"postgres://postgres:password@postgres-server:5432/postgres?sslmode=disable",
		"postgres://postgres:password@host:5432/mydb?sslmode=disable",
		"hostname",
		"host:5432",
		"host?sslmode=disable",
		"::1",
		"\xb0",
	}
	for _, tc := range testcases {
		f.Add(tc) // Use f.Add to provide a seed corpus
	}
	f.Fuzz(func(t *testing.T, orig string) {
		d, err := dsn.New(orig)
		if err != nil {
			t.Skip()
		}
		host := d.GetHost()
		scheme := d.GetScheme()
		if !utf8.ValidString(host) {
			t.Errorf("GetHost produced invalid UTF-8 string %q", host)
		}
		if !utf8.ValidString(scheme) {
			t.Errorf("GetScheme produced invalid UTF-8 string %q", scheme)
		}
	})
}

func TestDSN_GetUser(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "user postgres",
			dsnToTest: "postgres://postgres:password@host:5432/mydb?sslmode=disable",
			want:      "postgres",
			wantErr:   false,
		},
		{
			name:      "wrong format",
			dsnToTest: "postgres",
			want:      "",
			wantErr:   false,
		},
		{
			name:      "password with special characters",
			dsnToTest: "postgres://user-name:pas&!sword-with-hyphens@host-suffix.domain.com:5432/mydb-3?sslmode=require&connect_timeout=10s",
			want:      "user-name",
			wantErr:   false,
		},
		{
			name:      "field with -",
			dsnToTest: "postgres://user-name:password-with-hyphens@host-suffix.domain.com:5432/mydb-3?sslmode=require&connect_timeout=10s",
			want:      "user-name",
			wantErr:   false,
		},
		{
			name:      "...",
			dsnToTest: "postgres://postgres:password@postgres-server:5432/postgres?sslmode=disable",
			want:      "postgres",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetUser(); got != tt.want {
					t.Errorf("DSN.GetUser() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestDSN_GetPostgresURI(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "wrong format",
			dsnToTest: "postgres",
			want:      "host=postgres port=5432 user='' password='' dbname='' sslmode=''",
			wantErr:   false,
		},
		{
			name:      "password with quote, space and backslash",
			dsnToTest: `postgres://postgres:it's a \pass@host:5432/mydb?sslmode=disable`,
			want:      `host=host port=5432 user=postgres password='it\'s a \\pass' dbname=mydb sslmode=disable`,
			wantErr:   false,
		},
		{
			name:      "search_path without sslmode",
			dsnToTest: "postgres://postgres:password@host:5432/mydb?search_path=x",
			want:      "host=host port=5432 user=postgres password=password dbname=mydb sslmode='' search_path=x",
			wantErr:   false,
		},
		{
			name:      "bastion user with #",
			dsnToTest: "pg://user#target:password@bastion.example.com:55432/mydb?sslmode=require",
			want:      "host=bastion.example.com port=55432 user=user#target password=password dbname=mydb sslmode=require",
			wantErr:   false,
		},
		{
			name:      "complete",
			dsnToTest: "postgres://postgres:password@host:5432/mydb?sslmode=disable",
			want:      "host=host port=5432 user=postgres password=password dbname=mydb sslmode=disable",
			wantErr:   false,
		},
		{
			name:      "complete with search_path",
			dsnToTest: "postgres://postgres:password@host:5432/mydb?sslmode=disable&search_path=namespace",
			want:      "host=host port=5432 user=postgres password=password dbname=mydb sslmode=disable search_path=namespace",
			wantErr:   false,
		},
		{
			name:      "...",
			dsnToTest: "postgres://postgres:password@postgres-server:5432/postgres?sslmode=disable",
			want:      "host=postgres-server port=5432 user=postgres password=password dbname=postgres sslmode=disable",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Run(tt.name, func(t *testing.T) {
				d, err := dsn.New(tt.dsnToTest)
				if (err != nil) != tt.wantErr {
					t.Errorf("New(), wantErr %v", tt.wantErr)
					return
				}
				if tt.wantErr && d != nil {
					t.Errorf("expected d to be nil")
				}
				if !tt.wantErr {
					if got := d.GetPostgresURI(); got != tt.want {
						t.Errorf("DSN.GetPostgresURI() = %v, want %v", got, tt.want)
					}
				}
			})
		})
	}
}

func Test_DSN_GetPortInt(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      int
		wantErr   bool
	}{
		{
			name:      "port string",
			dsnToTest: "postgres://user:password@host:port/dbname",
			want:      5432,
			wantErr:   true,
		},
		{
			name:      "port int",
			dsnToTest: "postgres://user:password@host:5432/dbname",
			want:      5432,
			wantErr:   false,
		},
		{
			name:      "no port defined",
			dsnToTest: "postgres://user:password@host/dbname",
			want:      5432,
			wantErr:   false,
		},
		{
			name:      "pg://host:5433",
			dsnToTest: "pg://host:5433",
			want:      5433,
			wantErr:   false,
		},
		{
			name:      "min valid port",
			dsnToTest: "postgres://user:password@host:1/dbname",
			want:      1,
		},
		{
			name:      "port 80",
			dsnToTest: "postgres://user:password@host:80/dbname",
			want:      80,
		},
		{
			name:      "max valid port",
			dsnToTest: "postgres://user:password@host:65535/dbname",
			want:      65535,
		},
		{
			name:      "port zero returns default",
			dsnToTest: "postgres://user:password@host:0/dbname",
			want:      5432,
		},
		{
			name:      "port just above max returns default",
			dsnToTest: "postgres://user:password@host:65536/dbname",
			want:      5432,
		},
		{
			name:      "port far above max returns default",
			dsnToTest: "postgres://user:password@host:99999/dbname",
			want:      5432,
		},
		{
			name:      "port above max without scheme returns default",
			dsnToTest: "host:99999/dbname",
			want:      5432,
		},
		{
			name:      "port with leading zeros",
			dsnToTest: "postgres://user:password@host:0080/dbname",
			want:      80,
		},
		{
			name:      "port overflowing int returns default",
			dsnToTest: "postgres://user:password@host:99999999999999999999/dbname",
			want:      5432,
		},
		{
			name:      "negative port is rejected by New",
			dsnToTest: "postgres://user:password@host:-1/dbname",
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetPortInt(5432); got != tt.want {
					t.Errorf("DSN.GetPortInt() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func Test_DSN_GetPort(t *testing.T) {
	defaultPort := "5432"
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "port int",
			dsnToTest: "postgres://user:password@host:5432/dbname",
			want:      "5432",
			wantErr:   false,
		},
		{
			name:      "no port defined",
			dsnToTest: "postgres://user:password@host/dbname",
			want:      "5432",
			wantErr:   false,
		},
		{
			name:      "pg://host:5433",
			dsnToTest: "pg://host:5433",
			want:      "5433",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetPort(defaultPort); got != tt.want {
					t.Errorf("DSN.GetPort() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestNew(t *testing.T) {
	type args struct {
		dsn string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "ssh",
			args: args{
				dsn: "ssh://host",
			},
			wantErr: false,
		},
		{
			name: "pg",
			args: args{
				dsn: "pg://user:password@host:5432",
			},
			wantErr: false,
		},
		{
			name: "pg wrong port",
			args: args{
				dsn: "pg://user:password@host:port",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.args.dsn)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
		})
	}
}

func TestNew_RawUserinfo(t *testing.T) {
	tests := []struct {
		name     string
		dsn      string
		user     string
		password string
		host     string
		port     string
		dbname   string
		params   map[string]string
	}{
		{
			name:     "bastion user with #",
			dsn:      "pg://user#target:password@bastion.example.com:55432/mydb?sslmode=require",
			user:     "user#target",
			password: "password",
			host:     "bastion.example.com",
			port:     "55432",
			dbname:   "mydb",
			params:   map[string]string{"sslmode": "require"},
		},
		{
			name:     "# in user and password",
			dsn:      "pg://user#target:p#ss@host:5432/db?sslmode=require",
			user:     "user#target",
			password: "p#ss",
			host:     "host",
			port:     "5432",
			dbname:   "db",
			params:   map[string]string{"sslmode": "require"},
		},
		{
			name:     "/ ? space and @ in password",
			dsn:      "pg://user:p/s?s w@rd@host:5432/db",
			user:     "user",
			password: "p/s?s w@rd",
			host:     "host",
			port:     "5432",
			dbname:   "db",
			params:   map[string]string{},
		},
		{
			name:     "percent-encoded user is decoded as before",
			dsn:      "pg://user%23target:pw@host:5432/db",
			user:     "user#target",
			password: "pw",
			host:     "host",
			port:     "5432",
			dbname:   "db",
			params:   map[string]string{},
		},
		{
			name:     `" and \ in password`,
			dsn:      `pg://user:a"b\c@host/db`,
			user:     "user",
			password: `a"b\c`,
			host:     "host",
			port:     "",
			dbname:   "db",
			params:   map[string]string{},
		},
		{
			name:     "% not followed by hex digits in password",
			dsn:      "pg://user:100%@host/db",
			user:     "user",
			password: "100%",
			host:     "host",
			port:     "",
			dbname:   "db",
			params:   map[string]string{},
		},
		{
			name:     "no scheme",
			dsn:      "user#target:pw@host",
			user:     "user#target",
			password: "pw",
			host:     "host",
			port:     "",
			dbname:   "",
			params:   map[string]string{},
		},
		{
			name:     "user without password",
			dsn:      "pg://user#target@host:5432/db",
			user:     "user#target",
			password: "",
			host:     "host",
			port:     "5432",
			dbname:   "db",
			params:   map[string]string{},
		},
		{
			name:     "@ written %40 in a parameter value",
			dsn:      "pg://u:p@host/db?email=a%40b",
			user:     "u",
			password: "p",
			host:     "host",
			port:     "",
			dbname:   "db",
			params:   map[string]string{"email": "a@b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsn)
			if err != nil {
				t.Fatalf("New() unexpected error: %v", err)
			}
			if got := d.GetUser(); got != tt.user {
				t.Errorf("GetUser() = %q, want %q", got, tt.user)
			}
			if got := d.GetPassword(); got != tt.password {
				t.Errorf("GetPassword() = %q, want %q", got, tt.password)
			}
			if got := d.GetHost(); got != tt.host {
				t.Errorf("GetHost() = %q, want %q", got, tt.host)
			}
			if got := d.GetPort(""); got != tt.port {
				t.Errorf("GetPort() = %q, want %q", got, tt.port)
			}
			if got := d.GetDBName(); got != tt.dbname {
				t.Errorf("GetDBName() = %q, want %q", got, tt.dbname)
			}
			if got := d.GetParameters(); !maps.Equal(got, tt.params) {
				t.Errorf("GetParameters() = %v, want %v", got, tt.params)
			}
			if got := d.String(); got != tt.dsn {
				t.Errorf("String() = %q, want the original DSN %q", got, tt.dsn)
			}
		})
	}
}

func TestNew_NoScheme(t *testing.T) {
	tests := []struct {
		name    string
		dsn     string
		host    string
		port    string
		dbname  string
		params  map[string]string
		wantErr bool
	}{
		{name: "hostname", dsn: "hostname", host: "hostname", params: map[string]string{}},
		{name: "host and port", dsn: "host:5432", host: "host", port: "5432", params: map[string]string{}},
		{
			name:   "host and parameters",
			dsn:    "host?sslmode=disable",
			host:   "host",
			params: map[string]string{"sslmode": "disable"},
		},
		{
			name:   "host, port, dbname and parameters",
			dsn:    "host:5432/db?sslmode=disable",
			host:   "host",
			port:   "5432",
			dbname: "db",
			params: map[string]string{"sslmode": "disable"},
		},
		{name: "bare IPv6", dsn: "::1", host: "::1", params: map[string]string{}},
		{name: "bracketed IPv6 and port", dsn: "[::1]:5432", host: "::1", port: "5432", params: map[string]string{}},
		{name: "scheme with empty host", dsn: "postgres:///db", dbname: "db", params: map[string]string{}},
		{name: "non-numeric port", dsn: "host:port", wantErr: true},
		{name: "space in host", dsn: "my host", wantErr: true},
		{name: "empty", dsn: "", wantErr: true},
		{name: "whitespace", dsn: " ", wantErr: true},
		{name: "invalid UTF-8", dsn: "\xb0", wantErr: true},
		{name: "escaped invalid UTF-8", dsn: "%b0", wantErr: true},
		{name: "invalid UTF-8 with scheme", dsn: "pg://\xb0/db", wantErr: true},
		{name: "port only", dsn: ":5432", wantErr: true},
		{name: "parameters only", dsn: "?sslmode=disable", wantErr: true},
		{name: "user only", dsn: "user@", wantErr: true},
		{name: "user and dbname without host", dsn: "user:pw@/db", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsn)
			if tt.wantErr {
				if !errors.Is(err, dsn.ErrInvalidDSNFormat) {
					t.Errorf("New(%q) error = %v, want ErrInvalidDSNFormat", tt.dsn, err)
				}
				if d != nil {
					t.Errorf("New(%q) = %+v, want nil", tt.dsn, d)
				}
				return
			}
			if err != nil {
				t.Fatalf("New(%q) unexpected error: %v", tt.dsn, err)
			}
			if got := d.GetHost(); got != tt.host {
				t.Errorf("GetHost() = %q, want %q", got, tt.host)
			}
			if got := d.GetPort(""); got != tt.port {
				t.Errorf("GetPort() = %q, want %q", got, tt.port)
			}
			if got := d.GetDBName(); got != tt.dbname {
				t.Errorf("GetDBName() = %q, want %q", got, tt.dbname)
			}
			if got := d.GetParameters(); !maps.Equal(got, tt.params) {
				t.Errorf("GetParameters() = %v, want %v", got, tt.params)
			}
		})
	}
}

func TestNew_ErrorDoesNotLeakPassword(t *testing.T) {
	tests := []struct {
		name     string
		dsn      string
		password string
	}{
		{
			name:     "invalid port",
			dsn:      "pg://user:secret@host:54x2/db",
			password: "secret",
		},
		{
			name:     "invalid port with raw password",
			dsn:      "pg://user:s#cr/t@host:54x2/db",
			password: "s#cr/t",
		},
		{
			name:     "too long",
			dsn:      "pg://user:secret@host/" + strings.Repeat("a", dsn.MaxLength),
			password: "secret",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsn)
			if err == nil {
				t.Fatalf("New() = %v, want an error", d)
			}
			if !errors.Is(err, dsn.ErrInvalidDSNFormat) {
				t.Errorf("New() error = %v, want it to wrap ErrInvalidDSNFormat", err)
			}
			if strings.Contains(err.Error(), tt.password) {
				t.Errorf("New() error %q contains the password", err.Error())
			}
		})
	}
}

func TestNew_LengthLimit(t *testing.T) {
	t.Parallel()
	const prefix = "pg://user:pw@host:5432/"
	tests := []struct {
		name    string
		dsn     string
		wantErr bool
	}{
		{"at the limit", prefix + strings.Repeat("a", dsn.MaxLength-len(prefix)), false},
		{"one byte over the limit", prefix + strings.Repeat("a", dsn.MaxLength-len(prefix)+1), true},
		{"huge host", "http://user:pass@" + strings.Repeat("a", 1_000_000) + "/db", true},
		{"too long without scheme", strings.Repeat("a", 10_000), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d, err := dsn.New(tt.dsn)
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("New() of %d bytes: error = %v, want nil", len(tt.dsn), err)
				}
				if got := d.GetDBName(); len(got) != dsn.MaxLength-len(prefix) {
					t.Errorf("GetDBName() has %d bytes, want %d", len(got), dsn.MaxLength-len(prefix))
				}
				return
			}
			if err == nil {
				t.Fatalf("New() of %d bytes: error = nil, want ErrDSNTooLong", len(tt.dsn))
			}
			if !errors.Is(err, dsn.ErrDSNTooLong) {
				t.Errorf("New() error = %v, want it to wrap ErrDSNTooLong", err)
			}
			if !errors.Is(err, dsn.ErrInvalidDSNFormat) {
				t.Errorf("New() error = %v, want it to wrap ErrInvalidDSNFormat", err)
			}
			if len(err.Error()) > 100 {
				t.Errorf("New() error has %d bytes, want a short message without the DSN", len(err.Error()))
			}
		})
	}
}

func Test_DSN_GetPath(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "empty path",
			dsnToTest: "redis://host",
			want:      "",
			wantErr:   false,
		},
		{
			name:      "path=/0",
			dsnToTest: "redis://host/0",
			want:      "0",
			wantErr:   false,
		},
		{
			name:      "/sdf/sdf/sdf",
			dsnToTest: "/sdf/sdf/sdf",
			want:      "/sdf/sdf/sdf",
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetDBName(); got != tt.want {
					t.Errorf("DSN.GetPath() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func Test_DSN_GetScheme(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "empty scheme",
			dsnToTest: "host",
			want:      "",
			wantErr:   false,
		},
		{
			name:      "http scheme",
			dsnToTest: "http://url.com",
			want:      "http",
			wantErr:   false,
		},
		{
			name:      "https scheme",
			dsnToTest: "https://url.com",
			want:      "https",
			wantErr:   false,
		},
		{
			name:      "pg scheme",
			dsnToTest: "pg://user:password@sdfsdf",
			want:      "pg",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetScheme(); got != tt.want {
					t.Errorf("DSN.GetScheme() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func Test_DSN_GetHost(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "empty scheme",
			dsnToTest: "host",
			want:      "host",
			wantErr:   false,
		},
		{
			name:      "http scheme",
			dsnToTest: "http://url.com",
			want:      "url.com",
			wantErr:   false,
		},
		{
			name:      "https scheme",
			dsnToTest: "https://url.com",
			want:      "url.com",
			wantErr:   false,
		},
		{
			name:      "pg scheme",
			dsnToTest: "pg://user:password@sdfsdf",
			want:      "sdfsdf",
			wantErr:   false,
		},
		{
			name:      "...",
			dsnToTest: "postgres://postgres:password@postgres-server:5432/postgres?sslmode=disable",
			want:      "postgres-server",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetHost(); got != tt.want {
					t.Errorf("DSN.GetHost() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func Test_DSN_GetParameter(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		parameter string
		want      string
		wantErr   bool
	}{
		{
			name:      "empty parameter",
			dsnToTest: "host",
			parameter: "test",
			want:      "",
			wantErr:   false,
		},
		{
			name:      "empty parameter with good dsn",
			dsnToTest: "http://url.com",
			parameter: "test",
			want:      "",
			wantErr:   false,
		},
		{
			name:      "simple parameter",
			dsnToTest: "https://url.com/db?test=1",
			parameter: "test",
			want:      "1",
			wantErr:   false,
		},
		{
			name:      "double parameter",
			dsnToTest: "pg://user:password@sdfsdf?test=5&test=sdfsdf",
			parameter: "test",
			want:      "sdfsdf",
			wantErr:   false,
		},
		{
			name:      "multiple parameter",
			dsnToTest: "pg://user:password@sdfsdf?test5=5&test3=sdfsdf",
			parameter: "test5",
			want:      "5",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetParameter(tt.parameter); got != tt.want {
					t.Errorf("DSN.GetParameter() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "user postgres",
			dsnToTest: "postgres://postgres:password@host:5432/mydb?sslmode=disable",
			want:      "postgres://postgres:password@host:5432/mydb?sslmode=disable",
			wantErr:   false,
		},
		{
			name:      "wrong format",
			dsnToTest: "postgres",
			want:      "postgres",
			wantErr:   false,
		},
		{
			name:      "password with special characters",
			dsnToTest: "postgres://user-name:pas&!sword-with-hyphens@host-suffix.domain.com:5432/mydb-3?sslmode=require&connect_timeout=10s",
			want:      "postgres://user-name:pas&!sword-with-hyphens@host-suffix.domain.com:5432/mydb-3?sslmode=require&connect_timeout=10s",
			wantErr:   false,
		},
		{
			name:      "field with -",
			dsnToTest: "postgres://user-name:password-with-hyphens@host-suffix.domain.com:5432/mydb-3?sslmode=require&connect_timeout=10s",
			want:      "postgres://user-name:password-with-hyphens@host-suffix.domain.com:5432/mydb-3?sslmode=require&connect_timeout=10s",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v", tt.wantErr)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.String(); got != tt.want {
					t.Errorf("DSN.String() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func Test_DSN_GetPassword(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "simple password",
			dsnToTest: "postgres://user:password@host:5432/dbname",
			want:      "password",
			wantErr:   false,
		},
		{
			name:      "no port defined",
			dsnToTest: "postgres://user:password@host/dbname",
			want:      "password",
			wantErr:   false,
		},
		{
			name:      "no password",
			dsnToTest: "pg://host:5433",
			want:      "",
			wantErr:   false,
		},
		{
			name:      "complex password",
			dsnToTest: "pg://user:p%40ssw0rd!@host:5433",
			want:      "p@ssw0rd!",
			wantErr:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v, got %v", tt.wantErr, err)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.GetPassword(); got != tt.want {
					t.Errorf("DSN.GetPassword() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestGetParameters(t *testing.T) {
	// Create a DSN with multiple parameters
	dsnString := "postgres://user:password@host:5432/mydb?sslmode=disable&connect_timeout=10&search_path=public"
	d, err := dsn.New(dsnString)
	if err != nil {
		t.Fatalf("Failed to create DSN: %v", err)
	}

	// Get the parameters map
	params := d.GetParameters()

	// Verify expected parameters exist with correct values
	expected := map[string]string{
		"sslmode":         "disable",
		"connect_timeout": "10",
		"search_path":     "public",
	}

	for k, v := range expected {
		if params[k] != v {
			t.Errorf("GetParameters()[%q] = %q, want %q", k, params[k], v)
		}
	}

	// Verify map returned is a copy by modifying it
	params["new_param"] = "test"

	// Get parameters again and verify the original wasn't modified
	newParams := d.GetParameters()
	if _, exists := newParams["new_param"]; exists {
		t.Error("GetParameters() should return a copy, not a reference to the internal map")
	}
}

func TestSetParameter(t *testing.T) {
	tests := []struct {
		name       string
		dsnToTest  string
		paramKey   string
		paramValue string
		want       string
		wantErr    bool
	}{
		{
			name:       "add new parameter",
			dsnToTest:  "postgres://host:5432/mydb",
			paramKey:   "sslmode",
			paramValue: "disable",
			want:       "disable",
			wantErr:    false,
		},
		{
			name:       "update existing parameter",
			dsnToTest:  "postgres://host:5432/mydb?sslmode=require",
			paramKey:   "sslmode",
			paramValue: "disable",
			want:       "disable",
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v, got %v", tt.wantErr, err)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				// Set the parameter
				d = d.SetParameter(tt.paramKey, tt.paramValue)

				// Verify it was set correctly
				if got := d.GetParameter(tt.paramKey); got != tt.want {
					t.Errorf("After SetParameter, DSN.GetParameter(%q) = %v, want %v", tt.paramKey, got, tt.want)
				}

				// Check if parameters map contains expected value
				params := d.GetParameters()
				if params[tt.paramKey] != tt.want {
					t.Errorf("Parameters map[%q] = %v, want %v", tt.paramKey, params[tt.paramKey], tt.want)
				}
			}
		})
	}
}

func TestStringRedacted(t *testing.T) {
	tests := []struct {
		name      string
		dsnToTest string
		want      string
		wantErr   bool
	}{
		{
			name:      "no password",
			dsnToTest: "postgres://host:5432/mydb",
			want:      "postgres://host:5432/mydb",
			wantErr:   false,
		},
		{
			name:      "with password",
			dsnToTest: "postgres://user:password@host:5432/mydb?sslmode=disable",
			want:      "postgres://user:****@host:5432/mydb?sslmode=disable",
			wantErr:   false,
		},
		{
			name:      "with complex password",
			dsnToTest: "postgres://user-name:p@ssw0rd!@host-suffix.domain.com:5432/mydb-3?sslmode=require&connect_timeout=10s",
			want:      "postgres://user-name:****@host-suffix.domain.com:5432/mydb-3?connect_timeout=10s&sslmode=require",
			wantErr:   false,
		},
		{
			name:      "with no scheme",
			dsnToTest: "user:password@host",
			want:      "user:****@host",
			wantErr:   false,
		},
		{
			name:      "secret parameter without password",
			dsnToTest: "postgres://host:5432/mydb?api_key=super_secret_key&timeout=30",
			want:      "postgres://host:5432/mydb?api_key=****&timeout=30",
		},
		{
			name:      "secret parameters with password, case ignored",
			dsnToTest: "postgres://user:pw@host/db?sslpassword=x&sslmode=require&Access_Token=y",
			want:      "postgres://user:****@host/db?Access_Token=****&sslmode=require&sslpassword=****",
		},
		{
			name:      "secret word inside parameter name",
			dsnToTest: "pg://host/db?client_secret=s&aws_secret_access_key=k",
			want:      "pg://host/db?aws_secret_access_key=****&client_secret=****",
		},
		{
			name:      "exact secret names only",
			dsnToTest: "host?auth=a&session=s&authSource=admin",
			want:      "host?auth=****&authSource=admin&session=****",
		},
		{
			name:      "user without password",
			dsnToTest: "pg://user@host?token=t",
			want:      "pg://user@host?token=****",
		},
		{
			name:      "password without user",
			dsnToTest: "pg://:pw@host/db",
			want:      "pg://:****@host/db",
		},
		{
			name:      "IPv6 host",
			dsnToTest: "pg://user:pw@[::1]:5432/db",
			want:      "pg://user:****@[::1]:5432/db",
		},
		{
			name:      "percent-encoded secret parameter name",
			dsnToTest: "pg://host/db?pass%77ord=x",
			want:      "pg://host/db?password=****",
		},
		{
			name:      "nothing to hide keeps the original",
			dsnToTest: "postgres://host/db?timeout=30&sslmode=disable",
			want:      "postgres://host/db?timeout=30&sslmode=disable",
		},
		{
			name:      "empty secret parameter keeps the original",
			dsnToTest: "pg://host/db?token=",
			want:      "pg://host/db?token=",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := dsn.New(tt.dsnToTest)
			if (err != nil) != tt.wantErr {
				t.Errorf("New(), wantErr %v, got %v", tt.wantErr, err)
				return
			}
			if tt.wantErr && d != nil {
				t.Errorf("expected d to be nil")
			}
			if !tt.wantErr {
				if got := d.StringRedacted(); got != tt.want {
					t.Errorf("DSN.StringRedacted() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}
