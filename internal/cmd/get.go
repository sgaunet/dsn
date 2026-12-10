// Package cmd implements the command-line interface for the dsn tool.
package cmd

import (
	"fmt"

	"github.com/sgaunet/dsn/v3"
	"github.com/spf13/cobra"
)

// newGetCmd returns the get command and its subcommands, which print one component
// of the data source name.
func newGetCmd(o *options) *cobra.Command {
	getCmd := &cobra.Command{
		Use:   "get",
		Short: "",
		Long:  ``,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "please select a subcommand")
			if err != nil {
				return fmt.Errorf("writing output: %w", err)
			}
			return cmd.Help()
		},
	}
	getCmd.PersistentFlags().StringVar(&o.dsn, "d", "", dsnFlagUsage)

	getPort := newGetterCmd(o, "port", "port", func(d *dsn.DSN) string { return d.GetPort(o.defaultPort) })
	getPort.PersistentFlags().StringVar(&o.defaultPort, "p", "", portFlagUsage)

	getCmd.AddCommand(
		newGetterCmd(o, "scheme", "scheme", (*dsn.DSN).GetScheme),
		newGetterCmd(o, "dbname", "dbname", (*dsn.DSN).GetDBName),
		newGetterCmd(o, "host", "host", (*dsn.DSN).GetHost),
		getPort,
		newGetterCmd(o, "user", "user", (*dsn.DSN).GetUser),
		newGetterCmd(o, "password", "password", (*dsn.DSN).GetPassword),
	)
	return getCmd
}

// newGetterCmd returns a get subcommand named use, which prints the component what of
// the data source name, as returned by get.
func newGetterCmd(o *options, use, what string, get func(*dsn.DSN) string) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: "get " + what + " of data source name",
		Long:  "get " + what + " of data source name",
		RunE: func(cmd *cobra.Command, _ []string) error {
			d, err := o.parseDSN(cmd)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), get(d))
			if err != nil {
				return fmt.Errorf("writing output: %w", err)
			}
			return nil
		},
	}
}
