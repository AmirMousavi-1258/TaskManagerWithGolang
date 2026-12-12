package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type TaskStorage interface {
	SaveTask(task Task) (int64, error)
	GetAllTasks() ([]Task, error)
	GetTaskByID(id int64) (Task, error)
	DeleteTask(id int64) error
	UpdateTask(task Task) error
}
type Task struct {
	ID          int64
	Title       string
	Description string
	Completed   bool
}
type TaskManager struct {
	storage TaskStorage
}
type MemoryStorage struct {
	tasks  []Task
	nextID int64
}
type PostgersStorage struct {
	db *sql.DB
}

func NewPostgresStorage(db *sql.DB) *PostgersStorage {
	return &PostgersStorage{
		db: db,
	}
}
func NewTaskManager(ts TaskStorage) *TaskManager {
	return &TaskManager{
		storage: ts,
	}
}

// MemoryStorage

func (m *MemoryStorage) SaveTask(T Task) (int64, error) {
	T.ID = m.nextID
	m.tasks = append(m.tasks, T)
	m.nextID++
	return int64(m.nextID), nil
}
func (m MemoryStorage) GetAllTasks() ([]Task, error) {
	if len(m.tasks) != 0 {
		return m.tasks, nil
	} else {
		return m.tasks, nil
	}
}
func (m MemoryStorage) GetTaskByID(id int64) (Task, error) {
	for _, T := range m.tasks {
		if T.ID == id {
			return T, nil
		}
	}
	var T Task
	return T, errors.New("Can't found this task.")
}
func (m *MemoryStorage) DeleteTask(id int64) error {
	for i, ts := range m.tasks {
		if ts.ID == id {
			copy(m.tasks[i:], m.tasks[i+1:])
			var z Task
			m.tasks[len(m.tasks)-1] = z
			m.tasks = m.tasks[:len(m.tasks)-1]
			return nil
		}
	}
	return errors.New("Can't found this task.")
}
func (m *MemoryStorage) UpdateTask(T Task) error {
	for i, ts := range m.tasks {
		if ts.ID == T.ID {
			m.tasks[i].Title = T.Title
			m.tasks[i].Description = T.Description
			m.tasks[i].Completed = T.Completed
			return nil
		}
	}
	return errors.New("Can't found this task.")
}

// PostgresStorage

func (p *PostgersStorage) SaveTask(T Task) (int64, error) {
	var id int64
	que := `INSERT INTO tasks(title,description,completed) VALUES($1,$2,$3) RETURNING taskID`
	err := p.db.QueryRow(que, T.Title, T.Description, T.Completed).Scan(&id)
	return id, err
}
func (p PostgersStorage) GetAllTasks() ([]Task, error) {
	var t Task
	var ts []Task
	que := `SELECT taskid,title,description,completed FROM tasks`
	table, err := p.db.Query(que)
	defer table.Close()
	for table.Next() {
		table.Scan(&t.ID, &t.Title, &t.Description, &t.Completed)
		ts = append(ts, t)
	}
	if table.Err() != nil {
		return ts, table.Err()
	}
	return ts, err
}
func (p *PostgersStorage) GetTaskByID(id int64) (Task, error) {
	var t Task
	que := `SELECT * FROM tasks WHERE taskid = $1`
	row := p.db.QueryRow(que, id)
	if row == nil {
		return t, errors.New("cant find this task")
	}
	row.Scan(&t.ID, &t.Title, &t.Description, &t.Completed)
	return t, row.Err()
}
func (p *PostgersStorage) DeleteTask(id int64) error {

	que := `DELETE FROM tasks WHERE taskid = $1`
	result, err := p.db.Exec(que, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("there is no task with id %d", id)
	}
	return nil
}
func (p *PostgersStorage) UpdateTask(T Task) error {
	que := "UPDATE tasks SET title = $1, description = $2, completed = $3 WHERE taskid = $4"
	result, err := p.db.Exec(que, T.Title, T.Description, T.Completed, T.ID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if affected == 0 || err != nil {
		return fmt.Errorf("there is no task with id %d \n %s", T.ID, err)
	}
	return nil
}

// TaskManager

func (t *TaskManager) Add(T Task) (int64, error) {
	return t.storage.SaveTask(T)
}
func (t TaskManager) GetAll() ([]Task, error) {
	return t.storage.GetAllTasks()
}
func (t TaskManager) GetByID(id int64) (Task, error) {
	return t.storage.GetTaskByID(id)
}
func (t *TaskManager) Delete(id int64) error {

	return t.storage.DeleteTask(id)
}
func (t *TaskManager) Update(T Task) error {
	return t.storage.UpdateTask(T)
}

func main() {
	// ts := Task{
	// 	Title:       "job",
	// 	Description: "A Good Job",
	// 	Completed:   false,
	// }
	ts2 := Task{
		ID:          2,
		Title:       "russian book",
		Description: "A bad book",
		Completed:   false,
	}

	dsn := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", dsn)

	storage := NewPostgresStorage(db)
	manager := NewTaskManager(storage)

	// fmt.Println(TskMn.Add(ts3))
	fmt.Println(manager.Update(ts2))

	// --
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("connected to postgres")

}
