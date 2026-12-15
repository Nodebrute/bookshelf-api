package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"reflect"
	"strings"
)

type captureWriter struct {
	header http.Header
	status int
}

func (c *captureWriter) Header() http.Header {
	return c.header
}

func (c *captureWriter) Write(b []byte) (int, error) {
	return len(b), nil
}

func (c *captureWriter) WriteHeader(status int) {
	c.status = status
}

func jsonFallback(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//does any route match this request?
		if _, pattern := mux.Handler(r); pattern != "" {
			mux.ServeHTTP(w, r) // yes, normal handling
			return
		}
		//No match: let go decide 404 or 405
		cw := &captureWriter{header: http.Header{}}
		mux.ServeHTTP(cw, r)
		if allow := cw.header.Get("Allow"); allow != "" {
			w.Header().Set("Allow", allow) // keep the helpful Allow header
		}
		msg := "resource not found"
		if cw.status == http.StatusMethodNotAllowed {
			msg = "method not allowed"
		}
		writeJSON(w, cw.status, ResponseError{Error: msg})
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	if data == nil {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	//Check contentType - error 415
	contentType := r.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, ResponseError{Error: "Content-Type must be application/json"})
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) //1 Mb
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var typeError *json.UnmarshalTypeError
		var maxErr *http.MaxBytesError
		var syntaxErr *json.SyntaxError
		switch {
		// limit the body size so nobody can send 5 gb request
		case errors.As(err, &maxErr):
			writeJSON(w, http.StatusRequestEntityTooLarge, ResponseError{Error: "body must be 1MB or smaller"})
			return false
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			field := strings.TrimPrefix(err.Error(), "json: unknown field ")
			writeJSON(w, http.StatusBadRequest, ResponseError{
				Error: "unknown field " + field,
			})
			return false
		// if client sends {"title": check for io.ErrUnexpectedEOF
		case errors.Is(err, io.ErrUnexpectedEOF):
			writeJSON(w, http.StatusBadRequest, ResponseError{Error: "body contains badly-formed JSON"})
			return false
		case errors.As(err, &typeError):
			if typeError.Field == "" {
				writeJSON(w, http.StatusBadRequest, ResponseError{Error: "body must be a JSON object"})
				return false
			}
			writeJSON(w, http.StatusBadRequest, ResponseError{Error: fmt.Sprintf("%s must be %s", typeError.Field, jsonTypeName(typeError.Type))})
			return false
		case errors.Is(err, io.EOF):
			writeJSON(w, http.StatusBadRequest, ResponseError{Error: "body must not be empty"})
			return false
		case errors.As(err, &syntaxErr):
			writeJSON(w, http.StatusBadRequest, ResponseError{Error: fmt.Sprintf("body contains badly-formed JSON (at character %d)", syntaxErr.Offset)})
			return false
		default:
			writeJSON(w, http.StatusBadRequest, ResponseError{Error: "invalid json body"})
			return false
		}

	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ResponseError{Error: "body must contain a single JSON object"})
		return false
	}
	return true
}

func jsonTypeName(t reflect.Type) string {
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "an integer"
	case reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Slice, reflect.Array:
		return "an array"
	case reflect.Struct, reflect.Map:
		return "an object"
	default:
		return "a different type"
	}
}
