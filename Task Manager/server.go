package main

import "net/http"

func NewServer(manager *TaskManager) http.Handler {
	mux := http.NewServeMux()
	handler := NewTaskHandler(manager)

	mux.HandleFunc("GET /tasks", handler.GetAllTasks)
	mux.HandleFunc("POST /tasks", handler.GetAllTasks)
	mux.HandleFunc("GET /tasks/{id}", handler.GetAllTasks)
	mux.HandleFunc("DELETE /tasks/{id}", handler.GetAllTasks)
	mux.HandleFunc("PUT /tasks/{id}", handler.GetAllTasks)

	return loggingMiddleware(mux)
}
