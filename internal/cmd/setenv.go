package cmd

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

var prefixVar string

// validPrefix matches the prefixes allowed by --pr: the prefix goes unquoted into
// the variable names, so it must be a shell identifier (or empty).
var validPrefix = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// errNulByte is returned by checkValue for a value that contains a NUL byte.
var errNulByte = errors.New("contains a NUL byte, which an environment variable cannot hold")

// setEnvCmd represents the setenv command.
var setEnvCmd = &cobra.Command{
	Use:   "setenv",
	Short: "generate a bash script to set environment variables",
	Long:  `generate a bash script to set environment variables`,
	Run: func(_ *cobra.Command, _ []string) {
		if prefixVar != "" && !validPrefix.MatchString(prefixVar) {
			fmt.Fprintln(os.Stderr, "invalid prefix: must match [A-Za-z_][A-Za-z0-9_]*")
			os.Exit(1)
		}
		d := initDsnOrExit(dataSourceName)
		vars := []struct{ name, value string }{
			{"SCHEME", d.GetScheme()},
			{"DBNAME", d.GetDBName()},
			{"HOST", d.GetHost()},
			{"PORT", d.GetPort(defaultPort)},
			{"USER", d.GetUser()},
			{"PASSWORD", d.GetPassword()},
		}
		// Check every value before printing anything, so that nothing reaches stdout
		// on failure and the output stays safe to eval.
		for _, v := range vars {
			err := checkValue(prefixVar+v.name, v.value)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		for _, v := range vars {
			PrintVar(v.name, v.value)
		}
	},
}

// checkValue returns an error that names the variable, but never its value (it can
// be the password), if an environment variable cannot hold value.
func checkValue(name, value string) error {
	if strings.IndexByte(value, 0) >= 0 {
		return fmt.Errorf("%s %w", name, errNulByte)
	}
	return nil
}

// PrintVar prints an environment variable assignment to stdout with optional prefix.
// The value is single-quoted, so the output is safe to eval in a POSIX shell.
func PrintVar(name, value string) {
	fmt.Printf("export %s%s=%s\n", prefixVar, name, shellQuote(value))
}

// shellQuote returns s as a single POSIX shell word with the exact same content:
// s is wrapped in single quotes, and each "'" is written as '\''.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
