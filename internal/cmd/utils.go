package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sgaunet/dsn/v3"
	"github.com/spf13/cobra"
)

// dsnEnvVar is the environment variable read when --d is not given.
const dsnEnvVar = "DSN"

// errEmptyDSN is returned by resolveDSN when no data source name is given.
var errEmptyDSN = errors.New("data source name is empty")

// resolveDSN returns the data source name and its source, "--d" or "$DSN", for error
// messages. d is the value of --d, or nil if --d is not given. A given --d is used even
// if empty, so that --d "$UNSET" fails instead of silently reading $DSN. getenv is
// os.Getenv outside of the tests. The errors never contain the data source name.
func resolveDSN(d *string, getenv func(string) string) (string, string, error) {
	if d != nil {
		if *d == "" {
			return "", "", fmt.Errorf("%w: --d is given empty", errEmptyDSN)
		}
		return *d, "--d", nil
	}
	if v := getenv(dsnEnvVar); v != "" {
		return v, "$" + dsnEnvVar, nil
	}
	return "", "", fmt.Errorf("%w: use --d or set the %s environment variable", errEmptyDSN, dsnEnvVar)
}

// initDsnOrExit parses the data source name given by --d, or by $DSN if --d is not
// given. It prints the reason to stderr and exits with code 1 if it is empty or
// invalid. Nothing is written to stdout on failure, so the output of the commands
// stays safe to capture or eval.
func initDsnOrExit(cmd *cobra.Command) *dsn.DSN {
	var d *string
	if cmd.Flags().Changed("d") {
		d = &dataSourceName
	}
	value, source, err := resolveDSN(d, os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	parsed, err := dsn.New(value)
	if err != nil {
		// The error from dsn.New never contains the DSN, so it does not leak the password.
		fmt.Fprintf(os.Stderr, "%s: %v\n", source, err)
		os.Exit(1)
	}
	return parsed
}
