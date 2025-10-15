package mysqlModel

import (
	"gorm.io/gorm"
)

type ReturnRecord struct {
	gorm.Model
	BookID uint `json:"bookId"`
	UserID uint `json:"userId"`
}
