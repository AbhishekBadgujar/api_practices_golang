package services

import (
	"github.com/AbhishekBadgujar/api_practices_golang/internals/models"
	"github.com/AbhishekBadgujar/api_practices_golang/internals/repository"
)

type ServiceStruct struct {
	repo repository.RepositoryInterface
}

func NewServiceConstructor(repoarg repository.RepositoryInterface) *ServiceStruct {
	return &ServiceStruct{repo: repoarg}
}

type ServiceInterface interface {
	GetAllUsersService() ([]models.UserData, error)
	GetUserByIDService(id string) (*models.UserData, error)
	UpdateUserByIDService(id string, reqBody models.UserData) (*models.UserData, error)
	DeleteUserByIDService(id string) error
	CreateUserService(reqBody models.UserData) (*models.UserData, error)
}

func (s *ServiceStruct) GetAllUsersService() ([]models.UserData, error) {
	return s.repo.GetAllUsersDB()
}

func (s *ServiceStruct) GetUserByIDService(id string) (*models.UserData, error) {
	return s.repo.GetUserByIdDB(id)
}

func (s *ServiceStruct) UpdateUserByIDService(id string, reqBody models.UserData) (*models.UserData, error) {
	return s.repo.UpdateUserByIdDB(id, &reqBody)
}

func (s *ServiceStruct) DeleteUserByIDService(id string) error {
	return s.repo.DeleteUserByIdDB(id)
}

func (s *ServiceStruct) CreateUserService(reqBody models.UserData) (*models.UserData, error) {
	return s.repo.CreateUserDB(&reqBody)
}
