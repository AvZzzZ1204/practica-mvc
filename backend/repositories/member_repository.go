package repositories

import (
	"biblioteca-mvc/config"
	"biblioteca-mvc/models"
)

type MemberRepository struct{}

func (r *MemberRepository) Create(member *models.Member) error {
	return config.DB.Create(member).Error
}

func (r *MemberRepository) FindAll() ([]models.Member, error) {
	var members []models.Member
	err := config.DB.Find(&members).Error
	return members, err
}

func (r *MemberRepository) FindByID(id uint) (*models.Member, error) {
	var member models.Member
	err := config.DB.First(&member, id).Error
	return &member, err
}

func (r *MemberRepository) Update(member *models.Member) error {
	return config.DB.Save(member).Error
}

func (r *MemberRepository) Delete(id uint) error {
    return config.DB.Delete(&models.Member{}, id).Error
}