package middleware

import (
	"context"
	"mobIleLib/app/handler"
	"mobIleLib/app/model/mysqlModel"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/hertz-contrib/jwt"
)

func NewJWTMiddleware() *jwt.HertzJWTMiddleware {
	return &jwt.HertzJWTMiddleware{
		Key: []byte("testSecret"),
		Timeout:     time.Hour,
        MaxRefresh:  time.Hour,
		Authenticator: 	handler.LoginHandler,
		IdentityKey: "user_id",
		IdentityHandler: func(ctx context.Context, c *app.RequestContext) interface{} {
            claims := jwt.ExtractClaims(ctx, c)
		
            return claims["user_id"]
        },
		PayloadFunc: func(data interface{}) jwt.MapClaims {
			if v, ok := data.(*mysqlModel.User); ok {
				return jwt.MapClaims{
					"user_id": v.ID,
				}
			}
			return jwt.MapClaims{}
		},
		LoginResponse: func(ctx context.Context, c *app.RequestContext, code int, token string, expire time.Time) {
			c.JSON(code, map[string]interface{}{
				"code":   200,
				"token":  token,
				"expire": expire.Format(time.RFC3339),
			})
		},
	}
}