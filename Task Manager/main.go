package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Task struct {
	ID          int64
	Title       string
	Description string
	Completed   bool
}

// Middleware

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Println("Method :", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		since := time.Since(start)
		log.Println("Request Duration :", since)
	})
}

func main() {
	// ts := Task{
	// 	Title:       "job",
	// 	Description: "A Good Job",
	// 	Completed:   false,
	// }
	// ts2 := Task{
	// 	ID:          2,
	// 	Title:       "russian book",
	// 	Description: "A bad book",
	// 	Completed:   false,
	// }

	// DataBase Section -- --- -- -- -- - -- -- - --- -- -- -- -- - -

	dsn := os.Getenv("DATABASE_URL")
	db, err := sql.Open("pgx", dsn)

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("connected to postgres")

	storage := NewPostgresStorage(db)
	manager := NewTaskManager(storage)

	// Http Section  -- -- -- -- ---- --- --- --- -- -- -- - - --- -

	http.ListenAndServe(":8080", NewServer(manager))

}
