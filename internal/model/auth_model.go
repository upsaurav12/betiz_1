package model

import (
	"gorm.io/gorm"
)

type Auth struct {
	gorm.Model
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func init() {
	Register(&Auth{})
}
