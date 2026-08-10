package services

import (
	"errors"
	"time"

	"biblioteca-mvc/config"
	"biblioteca-mvc/dto"
	"biblioteca-mvc/models"
	"biblioteca-mvc/repositories"
	"gorm.io/gorm"
)

type LoanService struct {
	loanRepo   repositories.LoanRepository
	bookRepo   repositories.BookRepository
	memberRepo repositories.MemberRepository
}

func NewLoanService() *LoanService {
	return &LoanService{
		loanRepo:   repositories.LoanRepository{},
		bookRepo:   repositories.BookRepository{},
		memberRepo: repositories.MemberRepository{},
	}
}

// CreateLoan aplica las reglas de negocio:
// - El libro debe existir y estar disponible.
// - El socio debe existir y tener menos de 3 préstamos activos.
// - Se usa una transacción para actualizar el libro y crear el préstamo.
func (s *LoanService) CreateLoan(data dto.CreateLoanDTO) (*models.Loan, error) {
    // 1. Buscar libro por ISBN
    var book models.Book
    if err := config.DB.Where("isbn = ?", data.ISBN).First(&book).Error; err != nil {
        return nil, errors.New("libro no encontrado por ISBN")
    }
    if !book.Available {
        return nil, errors.New("el libro no está disponible para préstamo")
    }

    // 2. Buscar socio por Email
    var member models.Member
    if err := config.DB.Where("email = ?", data.Email).First(&member).Error; err != nil {
        return nil, errors.New("socio no encontrado por email")
    }

    // 3. Verificar límite de préstamos activos
    activeLoans, err := s.loanRepo.FindActiveByMember(member.ID)
    if err != nil {
        return nil, err
    }
    if len(activeLoans) >= member.MaxLoans {
        return nil, errors.New("el socio ha alcanzado el límite de préstamos (3)")
    }

    // 4. Crear préstamo
    loanDate := time.Now()
    dueDate := loanDate.AddDate(0, 0, 14)

    loan := models.Loan{
        BookID:   book.ID,
        MemberID: member.ID,
        LoanDate: loanDate,
        DueDate:  dueDate,
        Status:   "active",
    }

    // 5. Transacción atómica
    err = config.DB.Transaction(func(tx *gorm.DB) error {
        // Marcar libro como no disponible
        book.Available = false
        if err := tx.Save(&book).Error; err != nil {
            return err
        }
        // Crear préstamo
        if err := tx.Create(&loan).Error; err != nil {
            return err
        }
        return nil
    })

    if err != nil {
        return nil, errors.New("error al procesar el préstamo, intente nuevamente")
    }

    return s.loanRepo.FindByID(loan.ID)
}

// ReturnLoan maneja la devolución y calcula multa (simulada)
func (s *LoanService) ReturnLoan(loanID uint, returnDate *time.Time) (*models.Loan, error) {
    loan, err := s.loanRepo.FindByID(loanID)
    if err != nil {
        return nil, errors.New("préstamo no encontrado")
    }
    if loan.Status != "active" {
        return nil, errors.New("este préstamo ya fue devuelto")
    }

    // Determinar fecha de devolución
    var now time.Time
    if returnDate != nil {
        now = *returnDate
        // Validaciones
        if now.After(time.Now()) {
            return nil, errors.New("la fecha de devolución no puede ser futura")
        }
        if now.Before(loan.LoanDate) {
            return nil, errors.New("la fecha de devolución no puede ser anterior a la fecha de préstamo")
        }
    } else {
        now = time.Now()
    }

    loan.ReturnDate = &now
    loan.Status = "returned"

    // Calcular multa (1$ por día de retraso)
    var fine float64 = 0
    if now.After(loan.DueDate) {
        daysLate := int(now.Sub(loan.DueDate).Hours() / 24)
        fine = float64(daysLate) * 1.0
    }
    loan.Fine = fine

    // Transacción atómica
    err = config.DB.Transaction(func(tx *gorm.DB) error {
        // 1. Actualizar préstamo
        if err := tx.Save(loan).Error; err != nil {
            return err
        }
        // 2. Liberar libro
        book, err := s.bookRepo.FindByID(loan.BookID)
        if err != nil {
            return err
        }
        book.Available = true
        if err := tx.Save(book).Error; err != nil {
            return err
        }
        return nil
    })

    if err != nil {
        return nil, errors.New("error al procesar la devolución")
    }

    return loan, nil
}

func (s *LoanService) GetActiveLoansByMember(memberID uint) ([]models.Loan, error) {
	return s.loanRepo.FindActiveByMember(memberID)
}