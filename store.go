package main

import (
	"sync"
	"time"
)

var idemKeys = map[string]idemEntry{}

var seedTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
var books = seedBooks()

func seedBooks() map[string]Book {
	return map[string]Book{
		"1": {
			ID:        "1",
			Title:     "The Alchemist",
			Author:    "Paulo Coelho",
			CreatedAt: seedTime,
		},
		"2": {
			ID:        "2",
			Title:     "Atomic Habits",
			Author:    "James Clear",
			CreatedAt: seedTime,
		},
		"3": {
			ID:        "3",
			Title:     "Clean Code",
			Author:    "Robert C. Martin",
			CreatedAt: seedTime,
		},
	}
}

// reset store. It puts the data back to the starting seed
func resetStore() {
	mu.Lock()
	defer mu.Unlock()
	books = seedBooks()
	nextID = 4
	idemKeys = map[string]idemEntry{}
}

var (
	mu     sync.RWMutex
	nextID = 4
)

func findBook(id string) (Book, bool) {
	mu.RLock()
	defer mu.RUnlock()
	book, ok := books[id]
	return book, ok
}
