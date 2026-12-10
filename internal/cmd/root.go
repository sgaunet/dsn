package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

// dsnFlagUsage is the help text of --d.
const dsnFlagUsage = "data source name (default: $" + dsnEnvVar + ")"

// portFlagUsage is the help text of --p.
const portFlagUsage = "default port to print in case of no port in data source name"

// options holds the flag values of one command tree, so that each run starts from a
// clean state.
type options struct {
	dsn         string              // --d
	defaultPort string              // --p
	prefix      string              // --pr
	getenv      func(string) string // os.Getenv outside of the tests
}

// Execute runs the command line given by os.Args and exits with code 1 on failure.
// This is called by main.main().
func Execute() {
	code := run(os.Args[1:], os.Stdout, os.Stderr, os.Getenv)
	if code != 0 {
		os.Exit(code)
	}
}

// run runs the command line args with the given output streams and environment,
// and returns the exit code. On failure, the reason goes to stderr and nothing is
// written to stdout by the failing command.
func run(args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	if args == nil {
		// cobra reads os.Args when the args are nil.
		args = []string{}
	}
	rootCmd := newRootCmd(getenv)
	rootCmd.SetArgs(args)
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)
	cmd, err := rootCmd.ExecuteC()
	if err != nil {
		// cobra prints the usage errors (unknown command or flag) itself, but the
		// errors of a running command are silenced, see newRootCmd.
		if cmd.SilenceErrors {
			// The exit code still reports the failure if stderr cannot be written.
			_, _ = fmt.Fprintln(stderr, err)
		}
		return 1
	}
	return 0
}

// newRootCmd returns a new command tree, whose flags are bound to new options.
func newRootCmd(getenv func(string) string) *cobra.Command {
	o := &options{getenv: getenv}
	rootCmd := &cobra.Command{
		Use:   "dsn",
		Short: "Tool to extract easily informations of a data source name",
		Long:  `Tool to extract easily informations of a data source name`,
		// The usage would go to stdout, which must stay empty on failure.
		SilenceUsage: true,
		// Once the command line is valid, run prints the errors as is, without
		// cobra's "Error: " prefix.
		PersistentPreRun: func(cmd *cobra.Command, _ []string) {
			cmd.SilenceErrors = true
		},
	}
	// cobra prints the error to stderr, so the usage of a flag error goes there too.
	rootCmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w\n%s", err, cmd.UsageString())
	})
	rootCmd.AddCommand(newGetCmd(o), newSetenvCmd(o), newVersionCmd())
	return rootCmd
}
