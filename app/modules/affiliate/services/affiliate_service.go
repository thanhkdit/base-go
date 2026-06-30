package services

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"go-base-api/app/configs"
	"go-base-api/app/helpers"
	"go-base-api/app/modules/affiliate/models"
	"go-base-api/app/modules/affiliate/repositories"
	"go-base-api/app/modules/affiliate/requests/affiliate_requests"
	offerModels "go-base-api/app/modules/offer/models"
	sharedServices "go-base-api/app/shared/services"
	"go-base-api/global/global_services"
	"gorm.io/gorm"
	"path/filepath"
	"strings"
	"time"
)

type AffiliateService struct {
	*sharedServices.BaseService[models.UsersAffiliates]
	AffiliateRepository           *repositories.AffiliateRepository
	AffiliateAppSettingRepository *repositories.AffiliateAppSettingRepository
}

func NewAffiliateService(
	affiliateRepository *repositories.AffiliateRepository,
	affiliateAppSettingRepository *repositories.AffiliateAppSettingRepository,
) *AffiliateService {
	return &AffiliateService{
		BaseService:                   sharedServices.NewBaseService(affiliateRepository.BaseRepository),
		AffiliateRepository:           affiliateRepository,
		AffiliateAppSettingRepository: affiliateAppSettingRepository,
	}
}

func (service *AffiliateService) GetAffiliates() ([]models.UsersAffiliates, error) {
	users, err := service.AffiliateRepository.GetAffiliates()
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (service *AffiliateService) UpdateSettings(c *gin.Context, input *affiliate_requests.UpdateAffiliateSettingsRequest) error {
	user := helpers.GetCurrentUser(c)

	setting := models.AffiliateAppSetting{
		UserID:               user.ID,
		NotifyEnabled:        input.NotifyEnabled,
		BiometricAuthEnabled: input.BiometricAuthEnabled,
	}

	err := service.AffiliateAppSettingRepository.Where("user_id = ?", user.ID).First(&models.AffiliateAppSetting{}).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return service.AffiliateAppSettingRepository.Create(&setting)
		}
		return err
	}

	return service.AffiliateAppSettingRepository.Where("user_id = ?", user.ID).Updates(&setting).Error
}

func (service *AffiliateService) UpdateIDCard(c *gin.Context, input *affiliate_requests.UpdateIDCardRequest) error {
	user := helpers.GetCurrentUser(c)

    finalFrontName := user.ImageFrontIDCard
    finalBackName := user.ImageBackIDCard

    frontFile, errFront := c.FormFile("image_front_id_card")
    if errFront != nil {
        if user.ImageFrontIDCard == "" {
            return errors.New("image_front_id_card is required")
        }
    } else {
        newFrontFileName := fmt.Sprintf("%d_user%d_%s%s", time.Now().Unix(), user.ID, "front", filepath.Ext(frontFile.Filename))
        frontPath := fmt.Sprintf("%s/%s", configs.FolderIDCard, newFrontFileName)

        _, err := global_services.StorageService.UploadFile(frontFile, frontPath)
        if err != nil {
            return err
        }

        if user.ImageFrontIDCard != "" {
            _ = global_services.StorageService.DeleteFile(user.ImageFrontIDCard)
        }

        finalFrontName = newFrontFileName
    }

    backFile, errBack := c.FormFile("image_back_id_card")
    if errBack != nil {
        if user.ImageBackIDCard == "" {
            return errors.New("image_back_id_card is required")
        }
    } else {
        newBackFileName := fmt.Sprintf("%d_user%d_%s%s", time.Now().Unix(), user.ID, "back", filepath.Ext(backFile.Filename))
        backPath := fmt.Sprintf("%s/%s", configs.FolderIDCard, newBackFileName)

        _, err := global_services.StorageService.UploadFile(backFile, backPath)
        if err != nil {
            return err
        }

        if user.ImageBackIDCard != "" {
            _ = global_services.StorageService.DeleteFile(user.ImageBackIDCard)
        }

        finalBackName = newBackFileName
    }

	issueDate, err := helpers.ParseStringToDate(input.IssueDate)
	if err != nil {
		return err
	}
	birthDay, err := helpers.ParseStringToDate(input.BirthDay)
	if err != nil {
		return err
	}

	affiliate := models.UsersAffiliates{
		IssueDate:            issueDate,
		PlaceOfIssue:         input.PlaceOfIssue,
		BirthDay:             birthDay,
		ImageBackIDCard:      finalBackName,
		ImageFrontIDCard:     finalFrontName,
		IdentificationNumber: input.IdentificationNumber,
	}

	return service.AffiliateRepository.Where("id = ?", user.ID).Updates(&affiliate).Error
}

func (service *AffiliateService) UpdateFavoriteCategories(c *gin.Context, input *affiliate_requests.UpdateFavoriteCategoriesRequest) error {
	user := helpers.GetCurrentUser(c)

	return service.AffiliateRepository.Where("id = ?", user.ID).Updates(&models.UsersAffiliates{
		FavoriteCategories: input.CategoryItems,
	}).Error
}

func (service *AffiliateService) GetFavoriteCategories(c *gin.Context) ([]offerModels.CategoryItem, error) {
	user := helpers.GetCurrentUser(c)


	fmt.Println("user", user)
	fmt.Println("user.FavoriteCategories", user.FavoriteCategories)

	if user.FavoriteCategories == "" {
		return []offerModels.CategoryItem{}, nil
	}

	ids := strings.Split(user.FavoriteCategories, ",")
	fmt.Println("ids", ids)

	var items []offerModels.CategoryItem

	err := service.AffiliateRepository.DB.Model(&offerModels.CategoryItem{}).
		Where("id IN ?", ids).
		Where("status = ?", 1). // Active
		Find(&items).Error

	if err != nil {
		return nil, err
	}

	return items, nil
}
