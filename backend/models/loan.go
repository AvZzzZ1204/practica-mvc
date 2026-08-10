package models

import (
	"time"

	"gorm.io/gorm"
)

type Loan struct {
	gorm.Model
	BookID     uint       `json:"book_id"`
	MemberID   uint       `json:"member_id"`
	LoanDate   time.Time  `json:"loan_date"`
	DueDate    time.Time  `json:"due_date"`
	ReturnDate *time.Time `json:"return_date,omitempty"`
	Status     string     `json:"status" gorm:"default:'active'"` // active, returned
    Fine       float64    `json:"fine" gorm:"default:0"`
	Book   Book   `gorm:"foreignKey:BookID"`
	Member Member `gorm:"foreignKey:MemberID"`
}