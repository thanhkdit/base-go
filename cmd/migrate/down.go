package migrate

import (
	"fmt"
	commonConstants "go-base-api/common/constants"
	commonTypes "go-base-api/common/types"
	"go-base-api/core/database"
	"go-base-api/infra/migrations"
	"strconv"

	"github.com/spf13/cobra"
)

func newMigrateDownCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Rollback migrations",
		Args:  cobra.ExactArgs(1), // Accept exactly one argument: number of migrations
		Run: func(cmd *cobra.Command, args []string) {
			// Parse the number of migrations to rollback
			numMigrations, err := strconv.Atoi(args[0])
			if err != nil || numMigrations <= 0 {
				fmt.Printf("%sInvalid number of migrations.%s\n", commonConstants.Red, commonConstants.Reset)
				return
			}

			db := database.GetDB()
			migrations.LoadMigrations()

			// Fetch the executed migrations from the migrations table
			var migrationNames []string
			if err := db.Table("migrations").Order("id desc").Limit(numMigrations).Pluck("name", &migrationNames).Error; err != nil {
				fmt.Printf("%sError fetching migration records: %v%s\n", commonConstants.Red, err, commonConstants.Reset)
				return
			}

			// Process each migration in reverse order
			for _, migrationName := range migrationNames {
				migration := findMigrationByName(migrationName)

				if migration != nil {
					// Rollback the migration
					fmt.Printf("Rolling back migration: %s\n", migration.Name)
					if err := migration.Down(db); err != nil {
						fmt.Printf("%sRollback failed: %s, Error: %v%s\n", commonConstants.Red, migration.Name, err, commonConstants.Reset)
						return
					}

					// Remove the migration record from the migrations table
					if err := db.Table("migrations").Where("name = ?", migration.Name).Delete(nil).Error; err != nil {
						fmt.Printf("%sFailed to remove migration log: %s, Error: %v%s\n", commonConstants.Red, migration.Name, err, commonConstants.Reset)
						return
					}
					fmt.Printf("Migration %s rolled back successfully.\n", migration.Name)
				}
			}

			fmt.Printf("%sRollback completed successfully.%s\n", commonConstants.Green, commonConstants.Reset)
		},
	}
}

// Find a migration by name from AllMigrations
func findMigrationByName(name string) *commonTypes.Migration {
	for _, migration := range migrations.AllMigrations {
		if migration.Name == name {
			return &migration
		}
	}
	return nil
}
