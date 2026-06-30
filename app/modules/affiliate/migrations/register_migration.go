package migrations

import (
	commonTypes "go-base-api/common/types"
)

var UsersAffiliatesMigrations = []commonTypes.Migration{
	{
		Name: "1737362313_create_affiliate_app_settings_table",
		Up:   UpCreateAffiliateAppSettingsTable,
		Down: DownCreateAffiliateAppSettingsTable,
	},
	{
		Name: "1737369243_add_columns_identity_to_users_affiliates_table",
		Up:   UpAddColumnsIDentityToUsersAffiliatesTable,
		Down: DownAddColumnsIDentityToUsersAffiliatesTable,
	},
}
