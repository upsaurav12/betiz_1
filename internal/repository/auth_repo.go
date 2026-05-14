package repository

import (
	"gorm.io/gorm"
	"hello_world/internal/model"
)

type AuthRepo struct {
	DB *gorm.DB
}

func NewAuthRepo(db *gorm.DB) *AuthRepo {
	return &AuthRepo{DB: db}
}

func (r *AuthRepo) FindAll() ([]model.Auth, error) {
	var auths []model.Auth
	err := r.DB.Find(&auths).Error
	return auths, err
}

func (r *AuthRepo) Create(auth *model.Auth) error {
	return r.DB.Create(auth).Error
}
