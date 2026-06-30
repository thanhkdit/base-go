package initcmd

import "github.com/spf13/cobra"

func NewInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Init migrations",
	}
	cmd.AddCommand(newInitMigrationCmd())
	return cmd
}
