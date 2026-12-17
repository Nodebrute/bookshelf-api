package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func doRequest(t *testing.T, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	newRouter().ServeHTTP(rec, req)
	return rec
}

var jsonHeader = map[string]string{"Content-Type": "application/json"}

func TestListBooks(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		wantIDs []string
	}{
		{"all books", "/books", []string{"1", "2", "3"}},
		{"filter with no match", "/books?author=Nobody", []string{}},
		{"filter by author", "/books?author=James%20Clear", []string{"2"}},
		{"filter ignores case", "/books?author=james%20clear", []string{"2"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetStore()
			rec := doRequest(t, http.MethodGet, tt.path, "", jsonHeader)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, want 200", rec.Code)
			}
			//Decode the response
			var resp getBooksResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("response is not valid JSON: %v", err)
			}
			//check the order
			var ids []string
			for _, book := range resp.Data {
				ids = append(ids, book.ID)
			}
			if !slices.Equal(tt.wantIDs, ids) {
				t.Errorf("ids = %v, want %v", ids, tt.wantIDs)
			}

		})
	}
}

func TestCreateBook(t *testing.T) {
	tests := []struct {
		name       string
		header     map[string]string
		body       string
		wantStatus int
		wantError  string
	}{
		{"valid book", jsonHeader, `{"title":"Dune","author":"Frank Herbert"}`, http.StatusCreated, ""},
		{"json with charset", map[string]string{"Content-Type": "application/json; charset=utf-8"}, `{"title":"Emma","author":"Jane Austen"}`, http.StatusCreated, ""},
		{"empty title", jsonHeader, `{"title":"","author":"X"}`, http.StatusUnprocessableEntity, "author and title required"},
		{"title is only spaces", jsonHeader, `{"title":"   ","author":"X"}`, http.StatusUnprocessableEntity, "author and title required"},
		{"empty author", jsonHeader, `{"title":"Dune","author":""}`, http.StatusUnprocessableEntity, "author and title required"},
		{"missing fields", jsonHeader, `{}`, http.StatusUnprocessableEntity, "author and title required"},
		{"broken json", jsonHeader, `{"title":`, http.StatusBadRequest, "body contains badly-formed JSON"},
		{"empty body", jsonHeader, ``, http.StatusBadRequest, "body must not be empty"},
		{"unknown field", jsonHeader, `{"title":"Dune","author":"Frank Herbert","isbn":"1"}`, http.StatusBadRequest, `unknown field "isbn"`},
		{"title is a number", jsonHeader, `{"title":1,"author":"Frank Herbert"}`, http.StatusBadRequest, "title must be a string"},
		{"body is an array", jsonHeader, `[]`, http.StatusBadRequest, "body must be a JSON object"},
		{"two json values", jsonHeader, `{"title":"Dune","author":"Frank Herbert"}{"title":"Emma","author":"Jane Austen"}`, http.StatusBadRequest, "body must contain a single JSON object"},
		{"text plain", map[string]string{"Content-Type": "text/plain"}, `{"title":"Dune","author":"Frank Herbert"}`, http.StatusUnsupportedMediaType, "Content-Type must be application/json"},
		{"missing content type", nil, `{"title":"Dune","author":"Frank Herbert"}`, http.StatusUnsupportedMediaType, "Content-Type must be application/json"},
		{"body over 1MB", jsonHeader, `{"title":"` + strings.Repeat("a", 1<<20) + `","author":"X"}`, http.StatusRequestEntityTooLarge, "body must be 1MB or smaller"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetStore()
			rec := doRequest(t, http.MethodPost, "/books", tt.body, tt.header)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantError != "" {
				var got ResponseError
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("response is not valid JSON: %v", err)
				}
				if !strings.Contains(got.Error, tt.wantError) {
					t.Errorf("error = %q, want it to contain %q", got.Error, tt.wantError)
				}
			}
		})
	}
}
