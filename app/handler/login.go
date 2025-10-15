package handler

import (
	"context"
	"encoding/json"
	"mobIleLib/app/infras/mysql"
	"net/http"
	"net/url"

	"mobIleLib/app/model/mysqlModel"
	"gorm.io/gorm"
	"errors"
	"github.com/cloudwego/hertz/pkg/app"
)

type LoginResp struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
}

func LoginHandler(ctx context.Context, c *app.RequestContext) (interface{}, error) {
	// 获取请求参数
	appId:= "wxedff5de5180edd45"
	secret := "98e04b53749415150d490c428d173652"
	js_code := c.Query("js_code")
	grant_type:= "authorization_code"
	// 向api发送请求
	resp, err := http.PostForm("https://api.weixin.qq.com/sns/jscode2session", url.Values{
		"appid":      {appId},
		"secret":    {secret},
		"js_code":   {js_code},
		"grant_type": {grant_type},
	})

	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	// 处理响应
	var responseBody LoginResp
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		return nil, err
	}
	//第一次登录 创建用户
	var user *mysqlModel.User
	if user, err = mysql.GetUserByOpenId(ctx, responseBody.OpenID); errors.Is(err, gorm.ErrRecordNotFound) {
		if err := mysql.AddUser(ctx, mysqlModel.User{
			OpenID:     responseBody.OpenID,
		}); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	return user, nil
}