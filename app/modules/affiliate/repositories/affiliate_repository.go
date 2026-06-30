package repositories

import (
	"go-base-api/app/configs"
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/app/shared/repositories"
	coreModels "go-base-api/core/authentication/models"
	"time"

	"gorm.io/gorm"
)

type AffiliateRepository struct {
	*repositories.BaseRepository[models.UsersAffiliates]
}

func NewAffiliateRepository(db *gorm.DB) *AffiliateRepository {
	return &AffiliateRepository{
		BaseRepository: repositories.NewBaseRepository[models.UsersAffiliates](db),
	}
}

func (r *AffiliateRepository) WithTx(tx *gorm.DB) *AffiliateRepository {
	return &AffiliateRepository{
		BaseRepository: r.BaseRepository.WithTx(tx),
	}
}

func (r *AffiliateRepository) GetAffiliates() ([]models.UsersAffiliates, error) {
	var users []models.UsersAffiliates
	result := r.BaseRepository.DB.Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}
	return users, nil
}

func (r *AffiliateRepository) GetAffiliateByEmail(email string) (*models.UsersAffiliates, error) {
	var user *models.UsersAffiliates

	result := r.BaseRepository.DB.Where("email = ?", email).Where("status = ?", models.AffiliateStatusActive).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	return user, nil
}

func prepareDataAffiliate(affiliates *models.UsersAffiliates) *models.UsersAffiliates {
	affiliates.FromPlatformId = uint(configs.PlatformTingX)
	affiliates.Status = models.AffiliateStatusActive
	affiliates.Timezone = configs.DefaultTimezone
	affiliates.CompanyName = affiliates.FirstName + " " + affiliates.LastName
	affiliates.Country = configs.CountryVietnam

	return affiliates
}

func (r *AffiliateRepository) CreateUserAffiliate(affiliates *models.UsersAffiliates) error {
	prepareDataAffiliate(affiliates)
	accessToken := coreModels.GenerateToken(affiliates.ID, affiliates.Email)
	authKey := coreModels.GenerateAuthKey()
	affiliates.AccessToken = accessToken
	affiliates.AuthKey = authKey
	affiliates.ExpirationTime = time.Now().Unix() + coreModels.SessionLifeTime
	affiliates.Created = time.Now().Unix()
	affiliates.Updated = time.Now().Unix()

	result := r.BaseRepository.DB.Create(affiliates)
	if result.Error != nil {
		return result.Error
	}

	err := coreModels.CreateRoleAffiliate(affiliates)
	if err != nil {
		return err
	}

	return nil
}
