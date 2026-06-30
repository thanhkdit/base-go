package make

import "github.com/spf13/cobra"

func NewMakeCmd() *cobra.Command {
	return NewCreateMigrationCmd()
}
