package mysqlModel

import (
	"gorm.io/gorm"
)

type Book struct {
	gorm.Model
	ISBN string `json:"isbn"`
	Number int `json:"number"`
	Title string `json:"title"`
	Author string `json:"author"`
	Publisher string `json:"publisher"`
	BookDesc  string `json:"bookDesc"`
	Cover     string `json:"cover"`
}
