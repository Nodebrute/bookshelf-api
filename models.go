package main

import (
	"net/http"
	"time"
)

type ResponseError struct {
	Error string `json:"error"`
}

type CreateBookInput struct {
	Title  string `json:"title"`
	Author string `json:"author"`
}

type UpdateBookInput struct {
	Title  *string `json:"title"`
	Author *string `json:"author"`
}

type getBooksResponse struct {
	Data []Book `json:"data"`
}
type Book struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

type idemEntry struct {
	fingerprint string    //what the request body was
	book        Book      //what we created
	createdAt   time.Time //for expiring old keys
}

type captureWriter struct {
	header http.Header
	status int
}
