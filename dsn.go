// Package dsn provides utilities for parsing and manipulating database connection strings (DSN).
package dsn

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Error messages.
var (
	ErrInvalidDSNFormat  = errors.New("invalid DSN format")
	ErrInvalidParameters = errors.New("invalid parameters format, must be key=value")
)

// DSN represents a database source string.
type DSN struct {
	dsn        string
	scheme     string
	user       string
	password   string
	host       string
	port       string
	dbname     string
	parameters map[string]string
}

// New creates a new DSN from a string.
// Format: <scheme>://<user>:<password>@<host>:<port>/<dbname>?<parameters>.
//
// The user info is everything between "://" and the last "@". The user name ends
// at the first ":" of the user info, and the password is the rest. The user name
// and the password may be written as-is (for example "user#target" or "p/s?s w@rd")
// or percent-encoded (for example "user%23target"). If the user info only uses
// characters allowed by RFC 3986 (unreserved characters, sub-delims, ":" and %XX
// escapes), its %XX escapes are decoded. Otherwise it is read literally.
// Because the user info ends at the last "@", an "@" in a parameter value must be
// written "%40".
//
// The scheme is optional. Without one, the DSN is parsed the same way, for example
// "host", "host:5432", "host?sslmode=disable" or "user:pw@host/db", and a host is
// required. A bare IPv6 address such as "::1" is read as the host.
// The host must be valid UTF-8 and only use characters allowed in a host name.
//
// The returned error never contains the DSN, so it can be logged safely.
//
//nolint:cyclop
func New(dsn string) (*DSN, error) {
	// Reject paths that start with / and don't have a scheme or host part
	if strings.HasPrefix(dsn, "/") && !strings.Contains(dsn, "://") {
		return nil, fmt.Errorf("%w", ErrInvalidDSNFormat)
	}

	parsable, hasScheme := parsableDSN(dsn)
	u, err := parseURL(normalizeUserinfo(parsable))
	if err != nil {
		return nil, err
	}

	// Extract scheme, accounting for the placeholder
	scheme := u.Scheme
	if scheme == "placeholder" {
		scheme = ""
	}

	// Extract user and password
	user := ""
	password := ""
	if u.User != nil {
		user = u.User.Username()
		if pass, ok := u.User.Password(); ok {
			password = pass
		}
	}

	// Extract host and port
	host := u.Hostname()
	port := u.Port()

	// url.Parse lets bytes >= 0x80 through in the host, raw or %XX-escaped.
	if !utf8.ValidString(host) {
		return nil, fmt.Errorf("%w: host is not valid UTF-8", ErrInvalidDSNFormat)
	}
	if host == "" && !hasScheme {
		return nil, fmt.Errorf("%w: missing host", ErrInvalidDSNFormat)
	}

	// Extract path (dbname)
	dbname := strings.TrimPrefix(u.Path, "/")

	// Extract parameters
	parameters := make(map[string]string)
	for k, values := range u.Query() {
		if len(values) > 0 {
			parameters[k] = values[len(values)-1] // Use the last value if multiple exist
		}
	}

	d := DSN{
		dsn:        dsn,
		scheme:     scheme,
		user:       user,
		password:   password,
		host:       host,
		port:       port,
		dbname:     dbname,
		parameters: parameters,
	}
	return &d, nil
}

// GetUser returns the username component of the DSN.
func (d *DSN) GetUser() string {
	return d.user
}

// GetPassword returns the password component of the DSN.
func (d *DSN) GetPassword() string {
	return d.password
}

// GetHost returns the hostname component of the DSN.
func (d *DSN) GetHost() string {
	return d.host
}

// GetPort returns the port component of the DSN or the default port if not specified.
func (d *DSN) GetPort(defaultPort string) string {
	if d.port == "" {
		return defaultPort
	}
	return d.port
}

// GetPortInt returns the port component of the DSN as an integer or the default port if not specified or invalid.
func (d *DSN) GetPortInt(defaultPort int) int {
	portInt, err := strconv.Atoi(d.port)
	if err != nil {
		return defaultPort
	}
	return portInt
}

// GetParameter returns the value of a specific parameter or empty string if not found.
func (d *DSN) GetParameter(parameter string) string {
	if val, exists := d.parameters[parameter]; exists {
		return val
	}
	return ""
}

// GetParameters returns all parameters as a map.
func (d *DSN) GetParameters() map[string]string {
	paramsCopy := make(map[string]string, len(d.parameters))
	for k, v := range d.parameters {
		paramsCopy[k] = v
	}
	return paramsCopy
}

// GetDBName returns the database name component of the DSN.
func (d *DSN) GetDBName() string {
	return d.dbname
}

// GetPostgresURI returns a PostgreSQL connection string format.
// Values are quoted as libpq expects when they are empty or contain a space, "'" or "\".
func (d *DSN) GetPostgresURI() string {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		quotePGValue(d.GetHost()),
		quotePGValue(d.GetPort("5432")),
		quotePGValue(d.GetUser()),
		quotePGValue(d.GetPassword()),
		quotePGValue(d.GetDBName()),
		quotePGValue(d.GetParameter("sslmode")))

	// Add other parameters that need special handling
	if d.GetParameter("search_path") != "" {
		psqlInfo += " search_path=" + quotePGValue(d.GetParameter("search_path"))
	}

	return psqlInfo
}

// pgValueEscaper escapes the characters that are special inside a quoted libpq value.
var pgValueEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)

// quotePGValue quotes a value of a libpq key/value connection string when needed.
// In that format, an unquoted value ends at the first whitespace, "\" escapes the next
// character, and a leading "'" starts a quoted value.
func quotePGValue(v string) string {
	if v != "" && !strings.ContainsAny(v, " \t\n\r\v\f'\\") {
		return v
	}
	return "'" + pgValueEscaper.Replace(v) + "'"
}

// parsableDSN returns dsn in a form url.Parse reads, and whether dsn has a scheme.
// A DSN without a scheme gets a placeholder one.
func parsableDSN(dsn string) (string, bool) {
	if strings.Contains(dsn, "://") {
		return dsn, true
	}
	// url.Parse would split a bare IPv6 address ("::1") at its last ":".
	addr, err := netip.ParseAddr(dsn)
	if err == nil && addr.Is6() && addr.Zone() == "" {
		return "placeholder://[" + dsn + "]", false
	}
	return "placeholder://" + dsn, false
}

// normalizeUserinfo percent-encodes the user name and the password of a DSN
// (which must contain "://") when they are not already valid RFC 3986 user info,
// so that url.Parse reads them as-is.
// The user info is everything between "://" and the last "@".
func normalizeUserinfo(dsn string) string {
	sep := strings.Index(dsn, "://")
	at := strings.LastIndex(dsn, "@")
	if sep < 0 || at < sep+len("://") {
		return dsn
	}

	start := sep + len("://")
	userinfo := dsn[start:at]
	if isValidUserinfo(userinfo) {
		return dsn
	}

	var ui *url.Userinfo
	if user, password, found := strings.Cut(userinfo, ":"); found {
		ui = url.UserPassword(user, password)
	} else {
		ui = url.User(userinfo)
	}
	return dsn[:start] + ui.String() + dsn[at:]
}

// isValidUserinfo reports whether s only contains characters allowed in RFC 3986
// user info (unreserved characters, sub-delims, ":" and well-formed %XX escapes).
// "@" is accepted too, as url.Parse does, since the user info ends at the last "@".
func isValidUserinfo(s string) bool {
	for i := 0; i < len(s); i++ {
		switch {
		case isUserinfoChar(s[i]):
		case s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			i += 2
		default:
			return false
		}
	}
	return true
}

// isUserinfoChar reports whether c may appear as-is in user info: an unreserved
// character, a sub-delim, ":" or "@".
func isUserinfoChar(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') || ('0' <= c && c <= '9') ||
		strings.IndexByte("-._~!$&'()*+,;=:@", c) >= 0
}

// parseURL parses s with url.Parse. The error never contains s, because
// *url.Error quotes the whole URL, password included.
func parseURL(s string) (*url.URL, error) {
	u, err := url.Parse(s)
	if err == nil {
		return u, nil
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return nil, fmt.Errorf("%w: %w", ErrInvalidDSNFormat, urlErr.Err)
	}
	return nil, ErrInvalidDSNFormat
}

// isHex reports whether c is a hexadecimal digit.
func isHex(c byte) bool {
	return ('0' <= c && c <= '9') || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F')
}

// GetScheme returns the scheme component of the DSN.
func (d *DSN) GetScheme() string {
	return d.scheme
}

// String returns the original DSN string.
func (d *DSN) String() string {
	return d.dsn
}

// StringRedacted returns the DSN with the password redacted.
func (d *DSN) StringRedacted() string {
	// If there's no password, just return the original
	if d.password == "" {
		return d.dsn
	}

	// Otherwise, construct a redacted version
	var result strings.Builder

	if d.scheme != "" {
		result.WriteString(d.scheme)
		result.WriteString("://")
	}

	if d.user != "" {
		result.WriteString(d.user)
		result.WriteString(":****@")
	}

	result.WriteString(d.host)

	if d.port != "" {
		result.WriteString(":")
		result.WriteString(d.port)
	}

	if d.dbname != "" {
		result.WriteString("/")
		result.WriteString(d.dbname)
	}

	if len(d.parameters) > 0 {
		result.WriteString("?")

		paramStrs := make([]string, 0, len(d.parameters))
		for k, v := range d.parameters {
			paramStrs = append(paramStrs, k+"="+v)
		}

		result.WriteString(strings.Join(paramStrs, "&"))
	}

	return result.String()
}

// SetParameter sets or updates a parameter in the DSN.
//
func (d *DSN) SetParameter(key, value string) *DSN {
	d.parameters[key] = value
	return d
}
