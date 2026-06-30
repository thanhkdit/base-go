package migrations

import (
	commonTypes "go-base-api/common/types"
)

var OfferMigrations = []commonTypes.Migration{
	{
		Name: "1737608388_create_offer_platforms_table",
		Up:   UpCreateOfferPlatformsTable,
		Down: DownCreateOfferPlatformsTable,
	},
}
