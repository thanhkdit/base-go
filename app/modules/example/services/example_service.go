package services

import (
	"go-base-api/app/modules/example/models"
	"go-base-api/app/modules/example/repositories"
	sharedServices "go-base-api/app/shared/services"
)

type ExampleService struct {
	*sharedServices.BaseService[models.Example]
	ExampleRepository *repositories.ExampleRepository
}

func NewExampleService(exampleRepository *repositories.ExampleRepository) *ExampleService {
	return &ExampleService{
		BaseService:         sharedServices.NewBaseService(exampleRepository.BaseRepository),
		ExampleRepository: exampleRepository,
	}
}
