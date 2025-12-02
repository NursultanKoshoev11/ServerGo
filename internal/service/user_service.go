package service

import (
	"tcpserver/internal/models"
	"tcpserver/internal/repository"
)

type UserService struct {
	repository repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repository: repo}
}

func (service *UserService) DeleteUserByID(user_id int64) error {
	return service.repository.DeleteUserByID(user_id)
}
func (service *UserService) DeleteUserByEmail(email string) error {
	return service.repository.DeleteUserByEmail(email)
}

func (service *UserService) CreateUser(email, password string) (*models.User, error) {
	user := &models.User{
		Email:    email,
		Password: password,
	}
	err := service.repository.CreateUser(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (service *UserService) GetUserByEmail(email string) (*models.User, error) {
	return service.repository.GeUserByEmail(email)
}

func (service *UserService) GetUserByID(ID int64) (*models.User, error) {
	return service.repository.GetUserByID(ID)
}
