package books

import (
	"fmt"
	"library/models"
)

type BookController struct {
	repo BookRepository
}

func NewBookController(repo BookRepository) *BookController {
	if repo == nil {
		panic("Repository is nil")
	}

	return &BookController{
		repo: repo,
	}
}

func (c *BookController) GetAll() ([]models.Book, error) {
	books, err := c.repo.GetAll()

	if err != nil {
		return nil, fmt.Errorf("Error getting books %w", err)
	}

	return books, nil
}

func (c *BookController) GetById(id int) (*models.Book, error) {
	book, err := c.repo.GetById(id)

	if err != nil {
		return nil, fmt.Errorf("Error getting book, %w", err)
	}

	return book, nil
}

func (c *BookController) GetByName(name string) ([]models.Book, error) {
	books, err := c.repo.GetByName(name)

	if err != nil {
		return nil, fmt.Errorf("Error getting books %w", err)
	}

	return books, nil
}

func (c *BookController) GetByAuthor(author string) ([]models.Book, error) {
	books, err := c.repo.GetByAuthor(author)

	if err != nil {
		return nil, fmt.Errorf("Error getting books %w", err)
	}

	return books, nil
}
