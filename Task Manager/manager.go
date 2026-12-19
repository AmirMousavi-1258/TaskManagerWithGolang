package main

import (
	"fmt"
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
		return 0, fmt.Errorf("Add Error : %w", ErrInvalidTitle)
	}
	return t.storage.SaveTask(T)
}
func (t TaskManager) GetAll() ([]Task, error) {
	return t.storage.GetAllTasks()
}
func (t TaskManager) GetByID(id int64) (Task, error) {
	if id <= 0 {
		return Task{}, fmt.Errorf("GetByID Error : %w", ErrInvaildID)
	}
	return t.storage.GetTaskByID(id)
}
func (t *TaskManager) Delete(id int64) error {
	if id <= 0 {
		return fmt.Errorf("Delete Error : %w", ErrInvaildID)
	}
	return t.storage.DeleteTask(id)
}
func (t *TaskManager) Update(T Task) error {
	if strings.TrimSpace(T.Title) == "" {
		return fmt.Errorf("Update Error : %w", ErrInvalidTitle)
	}
	if T.ID <= 0 {
		return fmt.Errorf("Update Error : %w", ErrInvaildID)
	}
	return t.storage.UpdateTask(T)
}
