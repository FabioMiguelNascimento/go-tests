package models

type Book struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Author      string `json:"author"`
	PageCount   int    `json:"pageCount"`
	Genre       string `json:"genre"`
	RealeseDate string `json:"realeseDate"`
}
