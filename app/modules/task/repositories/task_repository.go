package repositories

import (
	"go-base-api/app/modules/task/models"
	"go-base-api/app/shared/repositories"

	"gorm.io/gorm"
)

type TaskRepository struct {
	*repositories.BaseRepository[models.Task]
}

// NewTaskRepository initializes a new TaskRepository.
func NewTaskRepository(db *gorm.DB) *TaskRepository {
	// return &TaskRepository{BaseRepository: baseRepo}

	return &TaskRepository{
		BaseRepository: repositories.NewBaseRepository[models.Task](db),
	}
}

func (r *TaskRepository) WithTx(tx *gorm.DB) *TaskRepository {
	return &TaskRepository{
		BaseRepository: r.BaseRepository.WithTx(tx),
	}
}

// CheckStatusMission check status mission.
func (r TaskRepository) CheckStatusMission(statusDinosPoint uint8, statusDinosPointRank uint8, taskID uint) bool {
	task, err := r.FindByID(taskID)
	if err != nil {
		return false
	}

	if task.StatusDinosPoint == statusDinosPoint && task.StatusDinosPointRank == statusDinosPointRank {
		return true
	}

	return false
}
