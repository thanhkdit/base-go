package repositories

import (
	"errors"
	"go-base-api/app/modules/setting/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type SettingRepository struct {
	*repositories.BaseRepository[models.Setting]
}

// NewSettingRepository initializes a new SettingRepository.
func NewSettingRepository(db *gorm.DB) *SettingRepository {
	// return &SettingRepository{BaseRepository: baseRepo}

	return &SettingRepository{
		BaseRepository: repositories.NewBaseRepository[models.Setting](db),
	}
}

func (r *SettingRepository) CheckAppKeyExisted(appKey string) (bool, error) {
	var setting *models.Setting

	err := r.BaseRepository.DB.
		Where("zma_key = ?", appKey).
		First(&setting).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func (r *SettingRepository) GetReferralProgramSetting() (*models.Setting, error) {
	var result *models.Setting

	err := r.BaseRepository.DB.
		Where("category_name = ?", models.CategoryNames["AffiliateGeneral"]).
		Where("param_name = ?", models.ParamNames["AffReferralProgram"]).
		First(&result).Error

	if err != nil {
		return nil, err
	}

	return result, nil
}
func (r *SettingRepository) GetParamByName(paramName string) (*models.Setting, error) {
	var result *models.Setting

	err := r.BaseRepository.DB.
		Where("param_name = ?", paramName).
		First(&result).Error

	if err != nil {
		return nil, err
	}

	return result, nil
}
