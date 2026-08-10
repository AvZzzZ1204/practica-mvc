package dto

import "time"

type CreateLoanDTO struct {
    ISBN  string `json:"isbn" binding:"required"`
    Email string `json:"email" binding:"required,email"`
}

type ReturnLoanDTO struct {
	ReturnDate *time.Time `json:"return_date,omitempty"` // formato RFC3339
}