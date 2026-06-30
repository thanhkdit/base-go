package migrate

import (
	"fmt"
	commonConstants "go-base-api/common/constants"
	"go-base-api/core/database"
	"go-base-api/infra/migrations"
	"time"

	"github.com/spf13/cobra"
)

func newMigrateUpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Run all migrations",
		Run: func(cmd *cobra.Command, args []string) {
			db := database.GetDB()
			migrations.LoadMigrations()

			for _, migration := range migrations.AllMigrations {
				// Check if the migration has already been executed
				var count int64
				if err := db.Table("migrations").Where("name = ?", migration.Name).Count(&count).Error; err != nil {
					fmt.Printf("%sError checking migration record: %v%s\n", commonConstants.Red, err, commonConstants.Reset)
					return
				}

				// If the migration has not been executed, run it and log it in the migrations table
				if count == 0 {
					fmt.Printf("Running migration: %s\n", migration.Name)
					if err := migration.Up(db); err != nil {
						fmt.Printf("%sMigration failed: %s, Error: %v%s\n", commonConstants.Red, migration.Name, err, commonConstants.Reset)
						return
					}

					// Record the migration details in the migrations table
					migrationRecord := migrations.MigrationRecord{
						Name:      migration.Name,
						CreatedAt: time.Now(), // Record the timestamp of the migration
					}
					if err := db.Table("migrations").Create(&migrationRecord).Error; err != nil {
						fmt.Printf("%sFailed to log migration: %s, Error: %v%s\n", commonConstants.Red, migration.Name, err, commonConstants.Reset)
						return
					}
					fmt.Printf("%sMigration %s ran successfully.%s\n", commonConstants.Green, migration.Name, commonConstants.Reset)
				}
			}
			fmt.Printf("\n%sMigrations completed successfully.%s\n", commonConstants.Green, commonConstants.Reset)
		},
	}
}
