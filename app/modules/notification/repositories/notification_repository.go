package repositories

import (
	"go-base-api/app/modules/notification/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type NotificationRepository struct {
	*repositories.BaseRepository[models.Notification]
}

// NewNotificationRepository initializes a new NotificationRepository.
func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	// return &NotificationRepository{BaseRepository: baseRepo}

	return &NotificationRepository{
		BaseRepository: repositories.NewBaseRepository[models.Notification](db),
	}
}

func (r *NotificationRepository) WithTx(tx *gorm.DB) *NotificationRepository {
	return &NotificationRepository{
		BaseRepository: r.BaseRepository.WithTx(tx),
	}
}
