package initcmd

import (
	"fmt"
	commonConstants "go-base-api/common/constants"
	"go-base-api/core/database"
	"go-base-api/infra/migrations"

	"github.com/spf13/cobra"
)

func newInitMigrationCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "migration",
		Short: "Create the migrations table to track executed migrations",
		Run: func(cmd *cobra.Command, args []string) {
			db := database.GetDB()

			// Run migration to create the "migrations" table
			if err := migrations.UpCreateMigrationsTable(db); err != nil {
				fmt.Printf("%sError creating migrations table: %v%s\n", commonConstants.Red, err, commonConstants.Reset)
				return
			}

			fmt.Printf("%sMigrations table created successfully.%s\n", commonConstants.Green, commonConstants.Reset)
		},
	}
}
