package mysql

import(
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"mobIleLib/app/model/mysqlModel"
)

var DB *gorm.DB

func init() {
	var err error
	DB, err = gorm.Open(mysql.Open("root:root@tcp(localhost:3306)/mobilelib?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	DB.AutoMigrate(
		&mysqlModel.Book{},
		&mysqlModel.User{},
		&mysqlModel.BorrowRecord{},
		&mysqlModel.ReturnRecord{},
	)
}