package cmd

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

// validPrefix matches the prefixes allowed by --pr: the prefix goes unquoted into
// the variable names, so it must be a shell identifier (or empty).
var validPrefix = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// errInvalidPrefix is returned by setenv for a --pr that is not a shell identifier.
var errInvalidPrefix = errors.New("invalid prefix: must match [A-Za-z_][A-Za-z0-9_]*")

// errNulByte is returned by checkValue for a value that contains a NUL byte.
var errNulByte = errors.New("contains a NUL byte, which an environment variable cannot hold")

// newSetenvCmd returns the setenv command, which prints the components of the data
// source name as shell export statements.
func newSetenvCmd(o *options) *cobra.Command {
	setEnvCmd := &cobra.Command{
		Use:   "setenv",
		Short: "generate a bash script to set environment variables",
		Long:  `generate a bash script to set environment variables`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.setenv(cmd)
		},
	}
	setEnvCmd.PersistentFlags().StringVar(&o.dsn, "d", "", dsnFlagUsage)
	setEnvCmd.PersistentFlags().StringVar(&o.defaultPort, "p", "", portFlagUsage)
	setEnvCmd.PersistentFlags().StringVar(&o.prefix, "pr", "",
		"prefix for environment variable names ([A-Za-z_][A-Za-z0-9_]*)")
	return setEnvCmd
}

// setenv prints the export statements of the setenv command. Every check is done
// before printing anything, so that nothing reaches stdout on failure and the output
// stays safe to eval.
func (o *options) setenv(cmd *cobra.Command) error {
	if o.prefix != "" && !validPrefix.MatchString(o.prefix) {
		return errInvalidPrefix
	}
	d, err := o.parseDSN(cmd)
	if err != nil {
		return err
	}
	vars := []struct{ name, value string }{
		{"SCHEME", d.GetScheme()},
		{"DBNAME", d.GetDBName()},
		{"HOST", d.GetHost()},
		{"PORT", d.GetPort(o.defaultPort)},
		{"USER", d.GetUser()},
		{"PASSWORD", d.GetPassword()},
	}
	for _, v := range vars {
		err = checkValue(o.prefix+v.name, v.value)
		if err != nil {
			return err
		}
	}
	for _, v := range vars {
		err = printVar(cmd.OutOrStdout(), o.prefix, v.name, v.value)
		if err != nil {
			return err
		}
	}
	return nil
}

// checkValue returns an error that names the variable, but never its value (it can
// be the password), if an environment variable cannot hold value.
func checkValue(name, value string) error {
	if strings.IndexByte(value, 0) >= 0 {
		return fmt.Errorf("%s %w", name, errNulByte)
	}
	return nil
}

// printVar writes an environment variable assignment to w with optional prefix.
// The value is single-quoted, so the output is safe to eval in a POSIX shell.
func printVar(w io.Writer, prefix, name, value string) error {
	_, err := fmt.Fprintf(w, "export %s%s=%s\n", prefix, name, shellQuote(value))
	if err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}

// shellQuote returns s as a single POSIX shell word with the exact same content:
// s is wrapped in single quotes, and each "'" is written as '\''.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
