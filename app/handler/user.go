package handler

import (
	"mobIleLib/app/infras/mysql"
	"mobIleLib/app/model/httpModel"
	"context"

	"github.com/cloudwego/hertz/pkg/app"
)

func UpdateUserUsernameHandler(ctx context.Context, c *app.RequestContext) {
	id, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, map[string]string{"error": "Unauthorized"})
		return
	}
	userID := uint(id.(float64))

	var req httpModel.UpdateUsernameRequest
	if err := c.Bind(&req); err != nil {
		c.JSON(400, map[string]string{"error": "Bad Request"})
		return
	}

	if err := mysql.UpdateUserUsername(ctx, userID, req.Username); err != nil {
		c.JSON(500, map[string]string{"error": "Internal Server Error"})
		return
	}

	c.JSON(200, map[string]interface{}{
		"code": 200,
		"message": "Username updated successfully",
	})
}

func GetUserInfoHandler(ctx context.Context, c *app.RequestContext) {
	id, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, map[string]string{"error": "Unauthorized"})
		return
	}
	userID := uint(id.(float64))
	user, err := mysql.GetUserById(ctx, userID)
	if err != nil {
		c.JSON(500, map[string]string{"error": "Internal Server Error"})
		return
	}
	c.JSON(200, map[string]interface{}{
		"code": 200,
		"data": user,
	})
}