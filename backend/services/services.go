package services

import (
	"errors"
	"itstep-system/models"
	"itstep-system/repositories"
	"itstep-system/utils"
)

type Service struct {
	Repo      *repositories.Repository
	JWTSecret string
}

func New(repo *repositories.Repository, secret string) *Service {
	return &Service{Repo: repo, JWTSecret: secret}
}

func (s *Service) Register(email, password, firstName, lastName string) (*models.User, string, error) {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, "", err
	}
	role := models.RoleStudent
	if email == "admin@itstep.kz" {
		role = models.RoleAdmin
	}
	user := models.User{Email: email, PasswordHash: hash, FirstName: firstName, LastName: lastName, Role: role}
	if err := s.Repo.DB.Create(&user).Error; err != nil {
		return nil, "", err
	}
	token, err := utils.GenerateToken(user.ID, string(user.Role), s.JWTSecret)
	return &user, token, err
}

func (s *Service) Login(email, password string) (*models.User, string, error) {
	var user models.User
	if err := s.Repo.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, "", err
	}
	if !utils.CheckPassword(password, user.PasswordHash) {
		return nil, "", errors.New("неверный пароль")
	}
	token, err := utils.GenerateToken(user.ID, string(user.Role), s.JWTSecret)
	return &user, token, err
}
