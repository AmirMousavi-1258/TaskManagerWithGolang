package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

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

	log.Println("connected to postgres")

	storage := NewPostgresStorage(db)
	manager := NewTaskManager(storage)

	// Http Section  -- -- -- -- ---- --- --- --- -- -- -- - - --- -

	http.ListenAndServe(":8080", NewServer(manager))

}
