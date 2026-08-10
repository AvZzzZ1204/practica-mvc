package dto

type CreateMemberDTO struct {
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
}

type UpdateMemberDTO struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}