package mysql

import (
	"mobIleLib/app/model/mysqlModel"
	"context"
)

func AddUser(ctx context.Context, user mysqlModel.User) error {
	if err := DB.WithContext(ctx).Create(&user).Error; err != nil {
		return err
	}
	return nil
}

func GetUserByOpenId(ctx context.Context, openId string) (*mysqlModel.User, error) {
	var user mysqlModel.User
	if err := DB.WithContext(ctx).Where("open_id = ?", openId).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}


func GetUserById(ctx context.Context, userID uint) (*mysqlModel.User, error) {
	var user mysqlModel.User
	if err := DB.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUserUsername(ctx context.Context, userID uint, username string) error {
	if err := DB.WithContext(ctx).Model(&mysqlModel.User{}).Where("id = ?", userID).Update("username", username).Error; err != nil {
		return err
	}
	return nil
}
