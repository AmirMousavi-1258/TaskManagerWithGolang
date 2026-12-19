package main

import (
	"log"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("Method : %s |Path : %s", r.Method, r.URL.Path)
		sr := newStatusRecorder(w)
		next.ServeHTTP(sr, r)
		since := time.Since(start)
		log.Printf("Duration : %s |status code : %d", since, sr.statusCode)
	})
}

func (st *statusRecorder) WriteHeader(code int) {
	st.statusCode = code
	st.ResponseWriter.WriteHeader(code)
}
