package migrations

import (
	"go-base-api/app/modules/users/migrations"
	commonTypes "go-base-api/common/types"
)

// ModuleMigrations Danh sách migrations của tất cả các module
var ModuleMigrations = [][]commonTypes.Migration{
	migrations.UserMigrations,
	//affiliate.UsersAffiliatesMigrations,
	//offer.OfferMigrations,
	// post.PostMigrations, // Thêm module mới tại đây
}
