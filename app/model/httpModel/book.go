package httpModel

import (
	"time"
	"mobIleLib/app/model/mysqlModel"
)

type BorrowRequest struct {
	ISBN string `json:"isbn"`
}

type AddBookRequest struct {
	ID        uint   `json:"id"`
	ISBN      string `json:"isbn"`
	Number    int    `json:"number"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Publisher string `json:"publisher"`
	Cover     string `json:"cover"`
	BookDesc  string `json:"bookDesc"`
	Status    int    `json:"status"`
}

type BorrowRecord struct {
	BorrowDate time.Time `json:"borrow_date"`
	// ReturnDate time.Time `json:"return_date"`
	Status	 int       `json:"status"` // 0: borrowed, 1: returned
	Book      mysqlModel.Book `json:"book"`
}