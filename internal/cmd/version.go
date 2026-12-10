package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version is set by goreleaser through ldflags.
var version = "development"

// newVersionCmd returns the version command.
func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "print version of the tool",
		Long:  `print version of the tool`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), version)
			if err != nil {
				return fmt.Errorf("writing output: %w", err)
			}
			return nil
		},
	}
}
