package service

import (
	"hello_world/internal/model"
	"hello_world/internal/repository"
)

type AuthService struct {
	Repo *repository.AuthRepo
}

func NewAuthService(repo *repository.AuthRepo) *AuthService {
	return &AuthService{Repo: repo}
}

func (s *AuthService) GetAuths() ([]model.Auth, error) {
	return s.Repo.FindAll()
}
