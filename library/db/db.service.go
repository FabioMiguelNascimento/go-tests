package db

import (
	"encoding/json"
	"io"
	"library/models"
	"os"
)

func LoadBooksDb() ([]models.Book, error) {
	data, err := readJsonData()

	if err != nil {
		return nil, err
	}

	return data, nil
}

func readJsonData() ([]models.Book, error) {
	booksFile, errorFile := os.Open("./data/books.json")

	if errorFile != nil {
		return nil, errorFile
	}

	defer booksFile.Close()

	data, errorData := io.ReadAll(booksFile)

	if errorData != nil {
		return nil, errorData
	}

	var result []models.Book

	json.Unmarshal([]byte(data), &result)

	if errorFile != nil {
		return nil, errorFile
	}

	return result, nil
}
