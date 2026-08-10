package repositories

import (
	"biblioteca-mvc/config"
	"biblioteca-mvc/models"
)

type LoanRepository struct{}

func (r *LoanRepository) Create(loan *models.Loan) error {
	return config.DB.Create(loan).Error
}

func (r *LoanRepository) FindActiveByMember(memberID uint) ([]models.Loan, error) {
    var loans []models.Loan
    err := config.DB.
        Where("member_id = ? AND status = ?", memberID, "active").
        Preload("Book").   // ← carga el libro relacionado
        Preload("Member"). // ← carga el socio relacionado
        Find(&loans).Error
    return loans, err
}

func (r *LoanRepository) FindByID(id uint) (*models.Loan, error) {
	var loan models.Loan
	err := config.DB.Preload("Book").Preload("Member").First(&loan, id).Error
	return &loan, err
}

func (r *LoanRepository) Update(loan *models.Loan) error {
	return config.DB.Save(loan).Error
}

func (r *LoanRepository) CountActiveByBook(bookID uint) (int64, error) {
    var count int64
    err := config.DB.Model(&models.Loan{}).
        Where("book_id = ? AND status = ?", bookID, "active").
        Count(&count).Error
    return count, err
}

func (r *LoanRepository) CountActiveByMember(memberID uint) (int64, error) {
    var count int64
    err := config.DB.Model(&models.Loan{}).
        Where("member_id = ? AND status = ?", memberID, "active").
        Count(&count).Error
    return count, err
}