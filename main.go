package main

import (
	"log"
	"net/http"
)

func newRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/{id}", getBook)
	mux.HandleFunc("GET /books", getBooks)
	mux.HandleFunc("POST /books", createBook)
	mux.HandleFunc("DELETE /books/{id}", deleteBook)
	mux.HandleFunc("PATCH /books/{id}", updateBook)
	return jsonFallback(mux)
}

func main() {
	log.Fatal(http.ListenAndServe(":8080", newRouter()))
}
