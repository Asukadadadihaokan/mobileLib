package mysqlModel

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	OpenID     string `json:"openId"`
	Username   string `json:"username"`
}