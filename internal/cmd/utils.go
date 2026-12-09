package cmd

import (
	"fmt"
	"os"

	"github.com/sgaunet/dsn/v3"
)

// initDsnOrExit parses dataSourceName, or prints the reason to stderr and exits with
// code 1 if it is empty or invalid. Nothing is written to stdout on failure, so the
// output of the commands stays safe to capture or eval.
func initDsnOrExit(dataSourceName string) *dsn.DSN {
	if dataSourceName == "" {
		fmt.Fprintln(os.Stderr, "data source name is empty")
		os.Exit(1)
	}
	d, err := dsn.New(dataSourceName)
	if err != nil {
		// The error from dsn.New never contains the DSN, so it does not leak the password.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return d
}
