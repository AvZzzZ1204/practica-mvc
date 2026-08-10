package services

import (
	"errors"
    "biblioteca-mvc/config"
	"biblioteca-mvc/dto"
	"biblioteca-mvc/models"
	"biblioteca-mvc/repositories"
)

type MemberService struct {
	repo repositories.MemberRepository
}

func NewMemberService() *MemberService {
	return &MemberService{repo: repositories.MemberRepository{}}
}

func (s *MemberService) Create(data dto.CreateMemberDTO) (*models.Member, error) {
	member := models.Member{
		Name:     data.Name,
		Email:    data.Email,
		MaxLoans: 3,
	}
	err := s.repo.Create(&member)
	return &member, err
}

func (s *MemberService) GetAll() ([]models.Member, error) {
	return s.repo.FindAll()
}

func (s *MemberService) GetByID(id uint) (*models.Member, error) {
	return s.repo.FindByID(id)
}

func (s *MemberService) Update(id uint, data dto.UpdateMemberDTO) (*models.Member, error) {
    member, err := s.repo.FindByID(id)
    if err != nil {
        return nil, errors.New("socio no encontrado")
    }
    if data.Name != "" {
        member.Name = data.Name
    }
    if data.Email != "" {
        member.Email = data.Email
    }
    err = s.repo.Update(member)
    return member, err
}

func (s *MemberService) Delete(id uint) error {
    // Verificar si el socio existe
    _, err := s.repo.FindByID(id)
    if err != nil {
        return errors.New("socio no encontrado")
    }

    // Verificar si hay préstamos activos para este socio
    var activeLoans int64
    config.DB.Model(&models.Loan{}).
        Where("member_id = ? AND status = ?", id, "active").
        Count(&activeLoans)
    if activeLoans > 0 {
        return errors.New("no se puede eliminar el socio porque tiene préstamos activos")
    }

    return s.repo.Delete(id)
}