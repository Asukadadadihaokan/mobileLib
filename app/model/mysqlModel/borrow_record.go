package mysqlModel

import (
	"gorm.io/gorm"
)

type BorrowRecord struct {
	gorm.Model
	BookID   uint `json:"bookId"`
	UserID   uint `json:"userId"`	
	Status   int `json:"status"` // 0: borrowed, 1: returned
}