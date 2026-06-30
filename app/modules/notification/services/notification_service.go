package services

import (
	"encoding/json"
	"go-base-api/app/helpers"
	affiliatesModels "go-base-api/app/modules/affiliate/models"
	"go-base-api/app/modules/notification/models"
	notificationModels "go-base-api/app/modules/notification/models"
	"go-base-api/app/modules/notification/repositories"
	rankModels "go-base-api/app/modules/rank/models"
	settingReferralModels "go-base-api/app/modules/setting_referral/models"
	taskModels "go-base-api/app/modules/task/models"
	taskRepositories "go-base-api/app/modules/task/repositories"
	sharedServices "go-base-api/app/shared/services"
	coreModels "go-base-api/core/authentication/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NotificationService struct {
	*sharedServices.BaseService[models.Notification]
	NotificationRepository *repositories.NotificationRepository
	TaskRepository         *taskRepositories.TaskRepository
}

// NewNotificationService initializes a new NotificationService.
func NewNotificationService(settingReferralRepo *repositories.NotificationRepository, settingRepo *taskRepositories.TaskRepository) *NotificationService {
	return &NotificationService{
		BaseService:            sharedServices.NewBaseService(settingReferralRepo.BaseRepository),
		NotificationRepository: settingReferralRepo,
		TaskRepository:         settingRepo,
	}
}

func (s *NotificationService) WithTx(tx *gorm.DB) *NotificationService {
	repo := s.NotificationRepository.WithTx(tx)
	return &NotificationService{
		BaseService: &sharedServices.BaseService[models.Notification]{
			Repo:       repo.BaseRepository,
			ApiService: s.BaseService.ApiService,
		},
		NotificationRepository: repo,
		TaskRepository:         s.TaskRepository.WithTx(tx),
	}
}

// CreateNotificationReferral Create notification for referral.
func (r *NotificationService) CreateNotificationReferral(c *gin.Context, affiliateID uint, userRegister *affiliatesModels.UsersAffiliates) error {
	userAuth := helpers.GetCurrentUser(c)

	if affiliateID > 0 {
		task, err := r.TaskRepository.FindByID(taskModels.TaskReferralID)
		if err != nil {
			return err
		}

		newAttributes := map[string]interface{}{
			"firstname":           userRegister.FirstName,
			"lastname":            userRegister.LastName,
			"referral_type":       userRegister.ReferralType,
			"referral_commission": userRegister.ReferralCommission,
			"add_dinos_point":     task.Point,
		}
		jsonNewAttributes, err := json.Marshal(newAttributes)

		if err != nil {
			return err
		}

		notification := &models.Notification{
			Title:         models.Title["NewReferral"],
			OldAttributes: "[]",
			NewAttributes: string(jsonNewAttributes),
			ActionID:      models.ActionNewReferrals,
			AffiliateID:   affiliateID,
			NewUnit:       settingReferralModels.ReferralType[userRegister.ReferralType],
			ObjectID:      strconv.Itoa(int(userRegister.ID)),
			AuthorID:      userAuth.ID,
			AuthorRole:    coreModels.RoleIDs[coreModels.BaseAffiliate],
		}

		err = r.Create(notification)

		if err != nil {
			return err
		}
	}
	return nil
}

func (r *NotificationService) CreateNotification(notification *models.Notification) error {
	notification.Created = time.Now().Unix()
	notification.Updated = time.Now().Unix()

	err := r.NotificationRepository.Create(notification)
	if err != nil {
		return err
	}

	return nil
}

func (r *NotificationService) CreateNotificationChangeRank(c *gin.Context, affiliateID uint, oldRank *rankModels.Rank, newRank *rankModels.Rank) error {
	if oldRank.RankName == newRank.RankName {
		return nil
	}

	var title string
	var controllerID uint8
	if oldRank.RankID > newRank.RankID {
		title = "level_up"
		controllerID = notificationModels.LevelUp
	} else {
		title = "level_down"
		controllerID = notificationModels.LevelDown
	}

	newAttributes := map[string]interface{}{
		title: newRank.RankName,
	}
	jsonNewAttributes, err := json.Marshal(newAttributes)
	if err != nil {
		return err
	}

	//TODO pusher dinos chanel: dinos-point-channel-...
	notificationData := &models.Notification{
		Title:         "Change rank",
		NewAttributes: string(jsonNewAttributes),
		ControllerID:  controllerID,
		ActionID:      models.ActionChangeRank,
		AffiliateID:   affiliateID,
		AuthorRole:    coreModels.RoleIDs[coreModels.BaseAffiliate],
		AuthorID:      helpers.GetCurrentUser(c).ID, //TODO user login id
	}
	err = r.CreateNotification(notificationData)

	if err != nil {
		return err
	}

	return nil
}
