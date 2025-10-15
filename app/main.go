package main

import (
    "github.com/cloudwego/hertz/pkg/app/server"

	"github.com/hertz-contrib/jwt"
	"mobIleLib/app/middleware"
	"mobIleLib/app/handler"

	// "context"
	// "mobIleLib/app/scripts"
)



func main() {
	// scripts.UpdateBookInfo(context.Background())
	
    h := server.Default()
	authMiddleware, err := jwt.New(middleware.NewJWTMiddleware())
	if err != nil {
		panic(err)
	}
    h.GET("/login", authMiddleware.LoginHandler)

	book := h.Group("/book")
	book.Use(authMiddleware.MiddlewareFunc())
	{
		book.POST("/borrow", handler.BorrowBookHandler)
		book.POST("/return", handler.ReturnBookHandler)
		book.POST("", handler.AddBookHandler)

		book.GET("/list", handler.ListBooksHandler)
		book.GET("/isbn", handler.GetBookByISBNHandler)

		book.GET("/borrowing", handler.GetBorrowingBooksHandler)
		book.GET("/borrowrecord", handler.GetBorrowRecordsHandler)

		book.GET("/info", handler.GetBookInfoByISBNHandler)
	}
	user := h.Group("/user")
	user.Use(authMiddleware.MiddlewareFunc())
	{
		user.GET("/userinfo", handler.GetUserInfoHandler)
		user.PUT("/username", handler.UpdateUserUsernameHandler)
	}
    h.Spin()

}
