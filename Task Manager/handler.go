package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type TaskHandler struct {
	manager *TaskManager
}

func NewTaskHandler(manager *TaskManager) *TaskHandler {
	tH := TaskHandler{
		manager: manager,
	}
	return &tH
}

func (h *TaskHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	tasks, errGetAll := h.manager.GetAll()

	if errGetAll != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println(errGetAll)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tasks)
}
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var t Task

	errJson := json.NewDecoder(r.Body).Decode(&t)
	if errJson != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, errAdd := h.manager.Add(t)
	if errAdd != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println(errAdd)
		return
	}

	response := map[string]any{
		"message": "Task created succesfully",
		"id":      id,
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	strId := r.PathValue("id")
	intId, errParse := strconv.ParseInt(strId, 10, 64)
	if errParse != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println(errParse)
		return
	}
	task, errGet := h.manager.GetByID(intId)
	if errGet != nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Println(errGet)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	strId := r.PathValue("id")
	intId, errParse := strconv.ParseInt(strId, 10, 64)
	if errParse != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println(errParse)
		return
	}
	errDel := h.manager.Delete(intId)
	if errDel != nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Println(errDel)
		return
	}
	w.WriteHeader(http.StatusOK)
}
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	strId := r.PathValue("id")
	intId, errParse := strconv.ParseInt(strId, 10, 64)
	if errParse != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println(errParse)
		return
	}
	var t Task
	errDec := json.NewDecoder(r.Body).Decode(&t)
	if errDec != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println(errDec)
		return
	}
	t.ID = intId
	errUpd := h.manager.Update(t)
	if errUpd != nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Println(errUpd)
		return
	}
	response := map[string]any{
		"message": "Task Updated succesfully",
		"id":      intId,
	}
	w.WriteHeader(http.StatusNoContent)
	json.NewEncoder(w).Encode(response)
}
