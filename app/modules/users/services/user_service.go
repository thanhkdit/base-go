package services

import (
	"go-base-api/app/modules/users/models"
	"go-base-api/app/modules/users/repositories"
	sharedServices "go-base-api/app/shared/services"
	authModel "go-base-api/core/authentication/models"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	*sharedServices.BaseService[models.User]
	UserRepository *repositories.UserRepository
}

// NewUserService initializes a new UserService.
func NewUserService(userRepo *repositories.UserRepository) *UserService {
	return &UserService{
		BaseService:    sharedServices.NewBaseService(userRepo.BaseRepository),
		UserRepository: userRepo,
	}
}

func (us *UserService) RegisterUser(name, email, password string) (*models.User, error) {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := us.UserRepository.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (us *UserService) Login(email, password string) (*authModel.LoginResponse, error) {
	return us.UserRepository.Login(email, password)
}

func (us *UserService) CheckAppKeyExisted(appKey string) (bool, error) {
	return us.UserRepository.CheckAppKeyExisted(appKey)
}

func (us *UserService) GetAffiliateByPhone(phone string, id int) ([]models.Affiliates, error) {
	return us.UserRepository.GetAffiliateByPhone(phone, id)
}
