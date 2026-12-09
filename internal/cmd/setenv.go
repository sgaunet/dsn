package cmd

import (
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
		PrintVar("SCHEME", d.GetScheme())
		PrintVar("DBNAME", d.GetDBName())
		PrintVar("HOST", d.GetHost())
		PrintVar("PORT", d.GetPort(defaultPort))
		PrintVar("USER", d.GetUser())
		PrintVar("PASSWORD", d.GetPassword())
	},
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
