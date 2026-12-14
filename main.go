package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/{id}", getBook)
	mux.HandleFunc("GET /books", getBooks)
	mux.HandleFunc("POST /books", createBook)
	mux.HandleFunc("DELETE /books/{id}", deleteBook)
	mux.HandleFunc("PATCH /books/{id}", updateBook)
	log.Fatal(http.ListenAndServe(":8080", jsonFallback(mux)))
}
