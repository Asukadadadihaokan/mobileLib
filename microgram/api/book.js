import request from './request'
export function bookInfo(isbn) {
  return request(
    `/book/isbn`,
    'GET',
    {
      isbn: isbn,
    }
  );
}

export function bookList() {
  return request(
    '/book/list',
    'GET',
    {}
  )
}

export function borrowBook(isbn) {
  return request(
    '/book/borrow',
    'POST',
    {
      'isbn': isbn
    }
  )
}

export function returnBook(isbn) {
  return request(
    '/book/return',
    'POST',
    {
      'isbn': isbn
    }
  )
}

export function borrowing() {
  return request(
    '/book/borrowing',
    'GET',
    {}
  )
}
export function borrowrecord() {
  return request(
    '/book/borrowrecord',
    'GET',
    {}
  )
}

export function addBook(book, status, num) {
  return request(
    '/book',
    'POST',
    {
      "id": book.ID,
      "number": num,
      "title": book.title,
      "isbn": book.isbn,
      "author": book.author,
      "publisher": book.publisher,
      "bookDesc": book.bookDesc,
      "cover": book.cover,
      "status": status
    }
  )
}

export function searchBookInfo(isbn) {
  return request(
    '/book/info',
    'GET',
    {
      isbn: isbn
    }
  )
}