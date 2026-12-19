package main

import "net/http"

func NewServer(manager *TaskManager) http.Handler {
	mux := http.NewServeMux()
	handler := NewTaskHandler(manager)

	mux.HandleFunc("GET /tasks", handler.GetAllTasks)
	mux.HandleFunc("POST /tasks", handler.CreateTask)
	mux.HandleFunc("GET /tasks/{id}", handler.GetTaskByID)
	mux.HandleFunc("DELETE /tasks/{id}", handler.DeleteTask)
	mux.HandleFunc("PUT /tasks/{id}", handler.UpdateTask)

	return loggingMiddleware(mux)
}
