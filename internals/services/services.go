package services

import (
	"errors"

	"github.com/AbhishekBadgujar/api_practices_golang/internals/auth"
	"github.com/AbhishekBadgujar/api_practices_golang/internals/models"
	"github.com/AbhishekBadgujar/api_practices_golang/internals/repository"
	"golang.org/x/crypto/bcrypt"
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
	RegisterService(req models.RegisterRequest) (*models.UserData, error)
	LoginService(req models.LoginRequest) (string, error)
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

func (s *ServiceStruct) RegisterService(req models.RegisterRequest) (*models.UserData, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := models.UserData{
		Name:         req.Name,
		Email:        req.Email,
		Age:          req.Age,
		PasswordHash: string(hash),
	}
	return s.repo.CreateUserDB(&user)
}

func (s *ServiceStruct) LoginService(req models.LoginRequest) (string, error) {
	user, err := s.repo.GetUserByEmailDB(req.Email)
	if err != nil {
		// return generic message to prevent user enumeration
		return "", errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	return auth.GenerateToken(user.Uid, user.Email)
}
