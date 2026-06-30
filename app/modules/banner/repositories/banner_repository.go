package repositories

import (
	"go-base-api/app/helpers"
	"go-base-api/app/modules/banner/models"
	"go-base-api/app/modules/banner/requests/banner_requests"
	"go-base-api/app/shared/repositories"
	"go-base-api/app/shared/services" // Import shared services for ApplySearchConditions

	"gorm.io/gorm"
)

type BannerRepository struct {
	*repositories.BaseRepository[models.Banner]
}

func NewBannerRepository(db *gorm.DB) *BannerRepository {
	return &BannerRepository{
		BaseRepository: repositories.NewBaseRepository[models.Banner](db),
	}
}

func (br *BannerRepository) GetBanners(query *banner_requests.ListBannerRequest) ([]models.Banner, int64, error) {
	var banners []models.Banner
	var total int64

	db := br.DB.Model(&models.Banner{})

	// Tự động tạo các điều kiện tìm kiếm từ query struct
	db = services.ApplySearchConditions(db, query)

	// Get total count
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated records using helper with ORDER BY date as unix timestamp
	offset := helpers.GetOffset(query.Page, query.PageSize)
	if err := db.Order("date DESC").Offset(offset).Limit(query.PageSize).Find(&banners).Error; err != nil {
		return nil, 0, err
	}

	return banners, total, nil
}
