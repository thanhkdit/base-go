package migrations

import (
	commonTypes "go-base-api/common/types"
	"sort"
)

// Cập nhật lại AllMigrations để lưu slice của Migration
var AllMigrations []commonTypes.Migration

func LoadMigrations() {
	// Gán tất cả các migration từ các module vào AllMigrations
	for _, migrations := range ModuleMigrations {
		AllMigrations = append(AllMigrations, migrations...)
	}

	// Sắp xếp lại AllMigrations theo tên (thứ tự tăng dần)
	sort.Slice(AllMigrations, func(i, j int) bool {
		// Lấy ra số trong tên file để so sánh (ví dụ "1_create_users_table.go" => 1)
		var migrationNameI, migrationNameJ int

		// So sánh số được trích xuất từ tên migration
		return migrationNameI < migrationNameJ
	})
}
