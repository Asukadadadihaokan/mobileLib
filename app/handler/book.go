package handler

import (
	"context"
	"errors"
	"mobIleLib/app/infras/mysql"
	"mobIleLib/app/model/httpModel"
	"mobIleLib/app/model/mysqlModel"

	"github.com/cloudwego/hertz/pkg/app"
	"gorm.io/gorm"

	"net/http"
	"fmt"
	"encoding/json"
)

type Resp struct {
	Code int    `json:"code"`
	Data BookInfo `json:"data"`
}
type BookInfo struct {
	BookName string `json:"bookName"`
	Author    string `json:"author"`
	BookDesc  string `json:"bookDesc"`
	Press     string `json:"press"`
	Pictures   string `json:"pictures"`
}

func BorrowBookHandler(ctx context.Context, c *app.RequestContext) {
	id, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, map[string]string{"error": "Unauthorized"})
		return
	}
	userID := uint(id.(float64))

	var req httpModel.BorrowRequest
	if err := c.Bind(&req); err != nil {
		c.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}
	book, err := mysql.GetBookByISBN(ctx, req.ISBN)
	if err != nil {
		c.JSON(404, map[string]string{"error": "Book not found"})
		return
	}

	if err := mysql.AddBorrowRecord(ctx, userID, book.ID); err != nil {
		c.JSON(500, map[string]string{"error": "Failed to borrow book"})
		return
	}
	c.JSON(200, map[string]interface{}{
		"code": 200,
		"message": "Book borrowed successfully",
	})
}

func ReturnBookHandler(ctx context.Context, c *app.RequestContext) {
	id, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, map[string]string{"error": "Unauthorized"})
		return
	}
	userID := uint(id.(float64))
	
	var req httpModel.BorrowRequest
	if err := c.Bind(&req); err != nil {
		c.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}
	// 先看有没有借出书
	// 事务
	err := mysql.DB.Transaction(func(tx *gorm.DB) error {
		user, err := mysql.GetUserById(ctx, userID)
		if err != nil {
			c.JSON(400, map[string]string{"error": "No user found"})
			return err
		}
		book, err := mysql.GetBookByISBN(ctx, req.ISBN)
		if err != nil {
			c.JSON(400, map[string]string{"error": "No book found"})
			return err
		}

		record, err := mysql.GetBorrowRrecord(ctx, user.ID, book.ID)
		if err != nil {
			c.JSON(400, map[string]string{"error": "No borrow record found"})
			return err
		}
		if err := mysql.AddReturnRecord(ctx, user.ID, book.ID); err != nil {
			c.JSON(500, map[string]string{"error": "Failed to return book"})
			return err
		}
		// 更新借书记录状态
		record.Status = 1
		if err := mysql.UpdateBorrowRecordStatus(ctx, record); err != nil {
			c.JSON(500, map[string]string{"error": "Failed to update borrow record"})
			return err
		}
		return nil
	})
	if err != nil {
		return
	}

	c.JSON(200, map[string]interface{}{
		"code": 200,
		"message": "Book returned successfully",
	})
}

func ListBooksHandler(ctx context.Context, c *app.RequestContext) {
	books, err := mysql.ListBooks(ctx)
	if err != nil {
		c.JSON(500, map[string]string{"error": "Failed to list books"})
		return
	}
	c.JSON(200, map[string]interface{}{
		"code": 200,
		// "message": "Books listed successfully",
		"data": books,
	})
}

func AddBookHandler(ctx context.Context, c *app.RequestContext) {
	var req httpModel.AddBookRequest
	if err := c.Bind(&req); err != nil {
		c.JSON(400, map[string]string{"error": "Invalid request"})
		return
	}
	var book *mysqlModel.Book
	if req.Status == 0{
		book = &mysqlModel.Book{
			ISBN:      req.ISBN,
			Number:    req.Number,
			Title:     req.Title,
			Author:    req.Author,
			Publisher: req.Publisher,
			Cover:     req.Cover,
			BookDesc:  req.BookDesc,
		}
	}
	//修改
	if req.Status == 1 {
		var err error
		book, err = mysql.GetBookByISBN(ctx, req.ISBN)
		if err != nil {
			c.JSON(404, map[string]string{"error": "Book not found"})
			return
		}
		book.Number = req.Number
	}

	if err := mysql.UpdateBook(ctx, book); err != nil {
		c.JSON(500, map[string]string{"error": "Failed to add book"})
		return
	}
	c.JSON(200, map[string]interface{}{
		"code": 200,
		"message": "Book added successfully",
	})
}


func GetBookByISBNHandler(ctx context.Context, c *app.RequestContext) {
	isbn := c.Query("isbn")
	book, err := mysql.GetBookByISBN(ctx, isbn)
	if err != nil {
		c.JSON(404, map[string]string{"error": "Book not found"})
		return
	}
	c.JSON(200, map[string]interface{}{
		"code": 200,
		"data": book,
	})
}

func GetBorrowRecordsHandler(ctx context.Context, c *app.RequestContext) {
	id, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, map[string]string{"error": "Unauthorized"})
		return
	}
	userID := uint(id.(float64))

	records, err := mysql.GetBorrowRrecordsByUserId(ctx, userID)
	if err != nil {
		c.JSON(500, map[string]string{"error": "Failed to get borrow records"})
		return
	}
	borrowRecord := make([]httpModel.BorrowRecord, 0)
	for _, record := range records {
		book, err := mysql.GetBookById(ctx, record.BookID)
		if err != nil {
			c.JSON(500, map[string]string{"error": "Failed to get book info"})
			return
		}
		borrowRecord = append(borrowRecord, httpModel.BorrowRecord{
			BorrowDate: record.CreatedAt,
			Status: record.Status,
			// ReturnDate: record.UpdatedAt,
			Book:      *book,
		})
	}
	c.JSON(200, map[string]interface{}{
		"code": 200,
		"data": borrowRecord,
	})
}

func GetBorrowingBooksHandler(ctx context.Context, c *app.RequestContext) {
	id, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, map[string]string{"error": "Unauthorized"})
		return
	}
	userID := uint(id.(float64))

	records, err := mysql.GetBorrowingBooks(ctx, userID)
	if err != nil {
		c.JSON(500, map[string]string{"error": "Failed to get borrowing records"})
		return
	}
	borrowRecord := make([]httpModel.BorrowRecord, 0)
	for _, record := range records {
		book, err := mysql.GetBookById(ctx, record.BookID)
		if err != nil {
			c.JSON(500, map[string]string{"error": "Failed to get book info"})
			return
		}
		borrowRecord = append(borrowRecord, httpModel.BorrowRecord{
			BorrowDate: record.CreatedAt,
			// ReturnDate: record.UpdatedAt,
			Book:      *book,
		})
	}
	c.JSON(200, map[string]interface{}{
		"code": 200,
		"data": borrowRecord,
	})
}

func GetBookInfoByISBNHandler(ctx context.Context, c *app.RequestContext) {
	isbn := c.Query("isbn")
	book, err := mysql.GetBookByISBN(ctx, isbn)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(500, map[string]string{"error": "Failed to get book info"})
		return
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// 向api发送请求
		resp, err := http.Get(fmt.Sprintf("http://data.isbn.work/openApi/getInfoByIsbn?isbn=%s&appKey=ae1718d4587744b0b79f940fbef69e77", isbn))
		if err != nil {
			c.JSON(400, map[string]string{"error": "Failed to get book info"})
			return
		}
		defer resp.Body.Close()

		var book mysqlModel.Book
		// 处理响应
		var responseBody Resp
		if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
			c.JSON(400, map[string]string{"error": "Failed to decode response"})
			return
		}
		book.ISBN = isbn
		book.Title = responseBody.Data.BookName
		book.BookDesc = responseBody.Data.BookDesc
		var pictures []string
		if err := json.Unmarshal([]byte(responseBody.Data.Pictures), &pictures); err != nil {
			c.JSON(400, map[string]string{"error": "Failed to decode pictures"})
			return
		}
		book.Cover = pictures[0]
		book.Publisher = responseBody.Data.Press
		book.Author = responseBody.Data.Author

		c.JSON(200, map[string]interface{}{
			"code": 200,
			"status": 0, //代表后续是新增操作
			"data": book,
		})
	} else {
		c.JSON(200, map[string]interface{}{
			"code": 200,
			"status": 1, //代表后续是更新操作
			"data": book,
		})
	}
}
