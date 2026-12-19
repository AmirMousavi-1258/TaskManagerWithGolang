package main

import (
	"database/sql"
	"errors"
	"fmt"
)

type TaskStorage interface {
	SaveTask(task Task) (int64, error)
	GetAllTasks() ([]Task, error)
	GetTaskByID(id int64) (Task, error)
	DeleteTask(id int64) error
	UpdateTask(task Task) error
}

// constructor

func NewPostgresStorage(db *sql.DB) *PostgersStorage {
	return &PostgersStorage{
		db: db,
	}
}

type PostgersStorage struct {
	db *sql.DB
}

// Methodes

func (p *PostgersStorage) SaveTask(T Task) (int64, error) {
	var id int64
	que := `INSERT INTO tasks(title,description,completed) VALUES($1,$2,$3) RETURNING taskID`
	err := p.db.QueryRow(que, T.Title, T.Description, T.Completed).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("SaveTask Error : %w", err)
	}
	return id, nil
}
func (p PostgersStorage) GetAllTasks() ([]Task, error) {
	var t Task
	var ts []Task
	que := `SELECT taskid,title,description,completed FROM tasks`
	table, errQuery := p.db.Query(que)
	if errQuery != nil {
		return ts, fmt.Errorf("GetAllTask query Error : %w", errQuery)
	}
	defer table.Close()
	for table.Next() {
		errScan := table.Scan(&t.ID, &t.Title, &t.Description, &t.Completed)
		if errScan != nil {
			return ts, fmt.Errorf("GetAllTask Error : %w", errScan)
		}
		ts = append(ts, t)
	}
	if table.Err() != nil {
		return ts, fmt.Errorf("GetAllTask table Error : %w", table.Err())
	}
	return ts, nil
}
func (p *PostgersStorage) GetTaskByID(id int64) (Task, error) {
	var t Task
	que := `SELECT * FROM tasks WHERE taskid = $1`
	row := p.db.QueryRow(que, id)
	errScan := row.Scan(&t.ID, &t.Title, &t.Description, &t.Completed)
	if errScan != nil {
		if errors.Is(errScan, sql.ErrNoRows) {
			return t, fmt.Errorf("GetTaskByID Error : %w", ErrTaskNotFound)
		}
		return t, fmt.Errorf("GetTaskByID Error : %w", errScan)
	}

	return t, nil
}
func (p *PostgersStorage) DeleteTask(id int64) error {

	que := `DELETE FROM tasks WHERE taskid = $1`
	result, errExec := p.db.Exec(que, id)
	if errExec != nil {
		return fmt.Errorf("DeleteTask Error : %w", errExec)
	}
	affected, errRowAff := result.RowsAffected()
	if errRowAff != nil {
		return fmt.Errorf("DeleteTask Error : %w", errRowAff)
	}
	if affected == 0 {
		return fmt.Errorf("DeleteTask Error : %w", ErrTaskNotFound)
	}
	return nil
}
func (p *PostgersStorage) UpdateTask(T Task) error {
	que := "UPDATE tasks SET title = $1, description = $2, completed = $3 WHERE taskid = $4"
	result, errExec := p.db.Exec(que, T.Title, T.Description, T.Completed, T.ID)
	if errExec != nil {
		return fmt.Errorf("UpdateTask Error : %w", errExec)
	}
	affected, errAff := result.RowsAffected()
	if errAff != nil {
		return fmt.Errorf("UpdateTask Error : %w", errAff)
	}
	if affected == 0 {
		return fmt.Errorf("UpdateTask Error : %w", ErrTaskNotFound)
	}
	return nil
}
