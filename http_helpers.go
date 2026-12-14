package main

import (
	"encoding/json"
	"log"
	"net/http"
)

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
