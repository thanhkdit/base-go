package cmd

import (
	"go-base-api/cmd/initcmd" // Import lệnh initcmd
	"go-base-api/cmd/make"
	"go-base-api/cmd/migrate"
	"go-base-api/cmd/serve"

	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "go-base-api",
		Short: "CLI tool for Go Base API project",
	}

	// Thêm lệnh migrate
	rootCmd.AddCommand(initcmd.NewInitCmd())
	rootCmd.AddCommand(migrate.NewMigrateCmd())
	rootCmd.AddCommand(serve.NewServeCmd())
	rootCmd.AddCommand(make.NewMakeCmd())

	return rootCmd
}
