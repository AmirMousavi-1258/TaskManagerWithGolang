package main

import (
	"errors"
	"strings"
)

type TaskManager struct {
	storage TaskStorage
}

func NewTaskManager(ts TaskStorage) *TaskManager {
	return &TaskManager{
		storage: ts,
	}
}

// TaskManager

func (t *TaskManager) Add(T Task) (int64, error) {
	if strings.TrimSpace(T.Title) == "" {
		return 0, errors.New("task title cannot be empty")
	}
	return t.storage.SaveTask(T)
}
func (t TaskManager) GetAll() ([]Task, error) {
	return t.storage.GetAllTasks()
}
func (t TaskManager) GetByID(id int64) (Task, error) {
	if id <= 0 {
		return Task{}, errors.New("task id should be positive")
	}
	return t.storage.GetTaskByID(id)
}
func (t *TaskManager) Delete(id int64) error {
	if id <= 0 {
		return errors.New("task id should be positive")
	}
	return t.storage.DeleteTask(id)
}
func (t *TaskManager) Update(T Task) error {
	if strings.TrimSpace(T.Title) == "" {
		return errors.New("task title cannot be empty")
	}
	if T.ID <= 0 {
		return errors.New("task id should be positive")
	}
	return t.storage.UpdateTask(T)
}
