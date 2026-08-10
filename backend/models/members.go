package models

import "gorm.io/gorm"

type Member struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	MaxLoans int    `json:"max_loans" gorm:"default:3"`
}