package configs

const (
	DefaultParamRequestPlatform = "request_platform_id"
)

type OfferCategory uint

// Category constants
const (
	CategoryInsurance OfferCategory = 1 // Bảo hiểm
	CategoryFinance   OfferCategory = 2 // Tài chính
	CategoryCosmetic  OfferCategory = 3 // Mỹ phẩm
)

func (s OfferCategory) String() string {
	switch s {
	case CategoryInsurance:
		return "Bảo hiểm"
	case CategoryFinance:
		return "Tài chính"
	case CategoryCosmetic:
		return "Mua sắm"
	default:
		return "Unknown"
	}
}

type Platform uint

// Platform constants
const (
	PlatformDinos Platform = 0 // Dinos
	PlatformTingX Platform = 1 // TingX
)

func (s Platform) String() string {
	switch s {
	case PlatformDinos:
		return "Dinos"
	case PlatformTingX:
		return "tingX"
	default:
		return "Unknown"
	}
}

var (
	TagInsurances = [8]string{"Oto", "Xe máy", "Sức khỏe", "Trẻ em", "Điện máy", "Nhà ở", "Tai nạn", "Du lịch"}
)
