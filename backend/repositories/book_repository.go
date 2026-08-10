package repositories

import (
	"biblioteca-mvc/config"
	"biblioteca-mvc/models"
)

type BookRepository struct{}

func (r *BookRepository) Create(book *models.Book) error {
	return config.DB.Create(book).Error
}

func (r *BookRepository) FindAll() ([]models.Book, error) {
	var books []models.Book
	err := config.DB.Find(&books).Error
	return books, err
}

func (r *BookRepository) FindByID(id uint) (*models.Book, error) {
	var book models.Book
	err := config.DB.First(&book, id).Error
	return &book, err
}

func (r *BookRepository) Update(book *models.Book) error {
	return config.DB.Save(book).Error
}	

func (r *BookRepository) Delete(id uint) error {
    return config.DB.Delete(&models.Book{}, id).Error
}