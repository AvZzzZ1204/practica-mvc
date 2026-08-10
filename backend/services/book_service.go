package services

import (
	"errors"
    "biblioteca-mvc/config"
	"biblioteca-mvc/dto"
	"biblioteca-mvc/models"
	"biblioteca-mvc/repositories"
)

type BookService struct {
	repo repositories.BookRepository
}

func NewBookService() *BookService {
	return &BookService{repo: repositories.BookRepository{}}
}

func (s *BookService) Create(data dto.CreateBookDTO) (*models.Book, error) {
	book := models.Book{
		Title:     data.Title,
		Author:    data.Author,
		ISBN:      data.ISBN,
		Available: true,
	}
	err := s.repo.Create(&book)
	return &book, err
}

func (s *BookService) GetAll() ([]models.Book, error) {
	return s.repo.FindAll()
}

func (s *BookService) GetByID(id uint) (*models.Book, error) {
	return s.repo.FindByID(id)
}

func (s *BookService) Update(id uint, data dto.UpdateBookDTO) (*models.Book, error) {
    book, err := s.repo.FindByID(id)
    if err != nil {
        return nil, errors.New("libro no encontrado")
    }
    if data.Title != "" {
        book.Title = data.Title
    }
    if data.Author != "" {
        book.Author = data.Author
    }
    if data.ISBN != "" {
        book.ISBN = data.ISBN
    }
    err = s.repo.Update(book)
    return book, err
}

func (s *BookService) Delete(id uint) error {
    // Obtener el libro
    book, err := s.repo.FindByID(id)
    if err != nil {
        return errors.New("libro no encontrado")
    }

    // Verificar que no esté prestado
    if !book.Available {
        return errors.New("no se puede eliminar el libro porque actualmente está prestado")
    }

    // Verificar préstamos activos (validación extra por consistencia)
    var activeLoans int64
    config.DB.Model(&models.Loan{}).
        Where("book_id = ? AND status = ?", id, "active").
        Count(&activeLoans)
    if activeLoans > 0 {
        return errors.New("no se puede eliminar el libro porque tiene préstamos activos")
    }

    return s.repo.Delete(id)
}