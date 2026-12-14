package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

func getBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	book, ok := findBook(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, ResponseError{Error: "book not found"})
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func getBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	author := query.Get("author")
	hasAuthor := query.Has("author")
	mu.RLock()
	bookSlice := make([]Book, 0, len(books))
	for _, book := range books {
		if hasAuthor && !strings.EqualFold(book.Author, author) {
			continue
		}
		bookSlice = append(bookSlice, book)
	}
	mu.RUnlock()
	slices.SortFunc(bookSlice, func(a, b Book) int {
		//compare the ids as numbers to avoid the bug [1,10,2]
		ai, _ := strconv.Atoi(a.ID)
		bi, _ := strconv.Atoi(b.ID)
		return cmp.Compare(ai, bi)
	})
	resp := getBooksResponse{Data: bookSlice}
	writeJSON(w, http.StatusOK, resp)
}

func createBook(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, ResponseError{Error: "Content-Type must be application/json"})
		return
	}
	// limit the body size so nobody can send 5 gb request
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) //1 Mb
	var in CreateBookInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ResponseError{Error: "body must be 1MB or smaller"})
			return
		}
		writeJSON(w, http.StatusBadRequest, ResponseError{Error: "invalid json body"})
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	in.Author = strings.TrimSpace(in.Author)
	// Check if author and title are available
	if in.Author == "" || in.Title == "" {
		writeJSON(w, http.StatusUnprocessableEntity, ResponseError{Error: "author and title required"})
		return
	}

	key := r.Header.Get("Idempotency-Key")
	fingerprint := in.Title + "\x00" + in.Author

	mu.Lock()
	if key != "" {
		if e, ok := idemKeys[key]; ok && time.Since(e.createdAt) < 24*time.Hour {
			mu.Unlock()
			if e.fingerprint != fingerprint {
				writeJSON(w, http.StatusUnprocessableEntity, ResponseError{Error: "idempotency key reused with a different request"})
				return
			}
			w.Header().Set("Idempotent-Replayed", "true")
			w.Header().Set("Location", "/books/"+e.book.ID)
			writeJSON(w, http.StatusCreated, e.book)
			return
		}
	}

	//Add book to books
	id := strconv.Itoa(nextID)
	nextID++
	book := Book{Author: in.Author, Title: in.Title, ID: id, CreatedAt: time.Now().UTC()}
	books[id] = book
	if key != "" {
		idemKeys[key] = idemEntry{
			fingerprint: fingerprint,
			book:        book,
			createdAt:   time.Now(),
		}
	}

	mu.Unlock()

	//Tell the client where book lives
	w.Header().Set("Location", "/books/"+id)
	writeJSON(w, http.StatusCreated, book)
}

func deleteBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	mu.Lock()
	_, ok := books[id]
	if !ok {
		mu.Unlock()
		writeJSON(w, http.StatusNotFound, ResponseError{Error: "this book does not exist"})
		return
	}
	delete(books, id)
	mu.Unlock()
	writeJSON(w, http.StatusNoContent, nil)
}

func updateBook(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, ResponseError{Error: "Content-Type must be application/json"})
		return
	}
	id := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) //1Mb
	var in UpdateBookInput
	//Decoding the request
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ResponseError{Error: "body must be 1MB or smaller"})
			return
		}
		writeJSON(w, http.StatusBadRequest, ResponseError{Error: "invalid json"})
		return
	}

	//Reject if neither field is sent
	if in.Title == nil && in.Author == nil {
		writeJSON(w, http.StatusUnprocessableEntity, ResponseError{Error: "at least one field required"})
		return
	}
	mu.Lock()
	book, ok := books[id]
	if !ok {
		mu.Unlock()
		writeJSON(w, http.StatusNotFound, ResponseError{Error: "this book does not exist"})
		return
	}
	if in.Title != nil {
		book.Title = strings.TrimSpace(*in.Title)
	}
	if in.Author != nil {
		book.Author = strings.TrimSpace(*in.Author)
	}

	if book.Author == "" || book.Title == "" {
		mu.Unlock()
		writeJSON(w, http.StatusUnprocessableEntity, ResponseError{Error: "author and title required"})
		return
	}
	books[id] = book
	mu.Unlock()
	writeJSON(w, http.StatusOK, book)
}
