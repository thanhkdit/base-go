package make

import (
	"fmt"
	commonConstants "go-base-api/common/constants"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// NewCreateMigrationCmd là command để tạo file migration
func NewCreateMigrationCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "make:migration [module_name] [migration_name]",
		Short: "Make migration",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			moduleName := args[0]
			migrationName := args[1]

			// Tạo file migration
			if err := createMigrationFile(moduleName, migrationName); err != nil {
				fmt.Printf("%sError: %v%s\n", commonConstants.Red, err, commonConstants.Reset) // In lỗi bằng màu đỏ
				os.Exit(1)
			}
			fmt.Printf("%sMigration created successfully!%s\n", commonConstants.Green, commonConstants.Reset) // In thành công bằng màu xanh lá
		},
	}
}

// Function to convert snake_case to PascalCase
func snakeToPascalCase(s string) string {
	words := strings.Split(s, "_")
	for i := 0; i < len(words); i++ {
		if len(words[i]) > 0 {
			words[i] = strings.ToUpper(string(words[i][0])) + strings.ToLower(words[i][1:])
		}
	}
	return strings.Join(words, "")
}

func createMigrationFile(moduleName, migrationName string) error {
	timestamp := time.Now().Unix()

	// Đường dẫn đến thư mục migrations của module
	modulePath := filepath.Join("app", "modules", moduleName, "migrations")
	if _, err := os.Stat(modulePath); os.IsNotExist(err) {
		return fmt.Errorf("module '%s' does not exist", moduleName)
	}

	// Tên file migration
	fileName := fmt.Sprintf("%d_%s.go", timestamp, strings.ToLower(migrationName))
	filePath := filepath.Join(modulePath, fileName)

	migrationNameCamelCase := snakeToPascalCase(migrationName)

	// Nội dung mẫu cho migration
	content := fmt.Sprintf(`package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

func Up%[2]s(db *gorm.DB) error {
	sql := "" // Up sql.
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to run migration %[1]s: %%v", err)
	}
	return nil
}

func Down%[2]s(db *gorm.DB) error {
	sql := "" // Down sql.
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("Failed to rollback migration %[1]s: %%v", err)
	}
	return nil
}
`, migrationName, migrationNameCamelCase)

	// Ghi file
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("%sFailed to create migration file: %v%s", commonConstants.Red, err, commonConstants.Reset)
	}

	fmt.Printf("Created migration: %s\n", filePath) // In thông báo thành công
	return nil
}
