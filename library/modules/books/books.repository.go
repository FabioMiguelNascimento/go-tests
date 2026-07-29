package books

import (
	"library/db"
	"library/models"
)

type BookRepository interface {
	GetAll() ([]models.Book, error)
	GetById(id int) (*models.Book, error)
	GetByName(name string) ([]models.Book, error)
	GetByAuthor(name string) ([]models.Book, error)
}

type JsonBookRepository struct{}

var _ BookRepository = JsonBookRepository{}

func (r JsonBookRepository) GetAll() ([]models.Book, error) {
	books, err := db.LoadBooksDb()
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (r JsonBookRepository) GetById(id int) (*models.Book, error) {
	books, err := db.LoadBooksDb()
	if err != nil {
		return nil, err
	}

	for _, book := range books {
		if book.Id == id {
			return &book, nil
		}
	}

	return nil, err
}

func (r JsonBookRepository) GetByAuthor(author string) ([]models.Book, error) {
	books, err := db.LoadBooksDb()
	if err != nil {
		return nil, err
	}

	var authorBooks []models.Book

	for _, book := range books {
		if book.Author == author {
			authorBooks = append(authorBooks, book)
		}
	}

	return authorBooks, nil
}

func (r JsonBookRepository) GetByName(name string) ([]models.Book, error) {
	books, err := db.LoadBooksDb()
	if err != nil {
		return nil, err
	}

	var namedBooks []models.Book
	for _, book := range books {
		if book.Name == name {
			namedBooks = append(namedBooks, book)
		}
	}

	return namedBooks, nil
}
