package mysql

import (
	"context"
	"mobIleLib/app/model/mysqlModel"
)

func AddBorrowRecord(ctx context.Context, userID uint, bookID uint) error {
	err := DB.WithContext(ctx).Create(&mysqlModel.BorrowRecord{
		UserID: userID,
		BookID: bookID,
		Status: 0,
	}).Error
	if err != nil {
		return err
	}
	return nil
}

func AddReturnRecord(ctx context.Context, userID uint, bookID uint) error {
	err := DB.WithContext(ctx).Create(&mysqlModel.ReturnRecord{
		UserID: userID,
		BookID: bookID,
	}).Error
	if err != nil {
		return err
	}
	return nil
}

func GetBorrowRrecord(ctx context.Context, userID uint, bookID uint) (*mysqlModel.BorrowRecord, error) {
	var record mysqlModel.BorrowRecord
	if err := DB.WithContext(ctx).Where("user_id = ? AND book_id = ? AND status = 0", userID, bookID).First(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

func UpdateBorrowRecordStatus(ctx context.Context, record *mysqlModel.BorrowRecord) error {
	if err := DB.WithContext(ctx).Updates(record).Error; err != nil {
		return err
	}
	return nil
}

func GetBookByISBN(ctx context.Context, isbn string) (*mysqlModel.Book, error) {
	var book mysqlModel.Book
	if err := DB.WithContext(ctx).Where("isbn = ?", isbn).First(&book).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func ListBooks(ctx context.Context) ([]mysqlModel.Book, error) {
	var books []mysqlModel.Book
	if err := DB.WithContext(ctx).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func AddBook(ctx context.Context, book *mysqlModel.Book) error {
	if err := DB.WithContext(ctx).Create(book).Error; err != nil {
		return err
	}
	return nil
}

func UpdateBook(ctx context.Context, book *mysqlModel.Book) error {
	if err := DB.WithContext(ctx).Save(book).Error; err != nil {
		return err
	}
	return nil
}

func GetBorrowRrecordsByUserId(ctx context.Context, userID uint) ([]mysqlModel.BorrowRecord, error) {
	var records []mysqlModel.BorrowRecord
	if err := DB.WithContext(ctx).Where("user_id = ?", userID).Order("created_at desc").Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func GetBorrowingBooks(ctx context.Context, userID uint) ([]mysqlModel.BorrowRecord, error) {
	var records []mysqlModel.BorrowRecord
	if err := DB.WithContext(ctx).Where("user_id = ? AND status = 0", userID).Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

func GetBookById(ctx context.Context, bookID uint) (*mysqlModel.Book, error) {
	var book mysqlModel.Book
	if err := DB.WithContext(ctx).Where("ID = ?", bookID).First(&book).Error; err != nil {
		return nil, err
	}
	return &book, nil
}