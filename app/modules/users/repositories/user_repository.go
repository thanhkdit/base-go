package repositories

import (
	"errors"
	"go-base-api/app/modules/setting/models"
	usersModel "go-base-api/app/modules/users/models"
	"go-base-api/app/shared/repositories"
	authenticationModel "go-base-api/core/authentication/models"
	"go-base-api/core/database"

	"gorm.io/gorm"
)

type UserRepository struct {
	*repositories.BaseRepository[usersModel.User]
}

// NewUserRepository initializes a new UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	// return &UserRepository{BaseRepository: baseRepo}

	return &UserRepository{
		BaseRepository: repositories.NewBaseRepository[usersModel.User](db),
	}
}

func (ur *UserRepository) CreateUser(user *usersModel.User) error {
	return database.DB.Create(user).Error
}

func (*UserRepository) Login(email string, password string) (*authenticationModel.LoginResponse, error) {
	user, err := authenticationModel.Login(email, password)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (ur *UserRepository) CheckAppKeyExisted(appKey string) (bool, error) {
	var setting *models.Setting

	err := ur.BaseRepository.DB.
		Where("param_name = ?", "zma_key").Where("param_value = ?", appKey).First(&setting).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func (ur *UserRepository) GetAffiliateByPhone(phone string, id int) ([]usersModel.Affiliates, error) {
	var users []usersModel.Affiliates

	query := ur.BaseRepository.DB
	query = query.Where("phone = ?", phone).Where("status NOT IN ?", []int{2, 3, 5})

	if id > 0 {
		query = query.Where("id = ?", id)
	}

	result := query.Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}

	return users, nil
}
