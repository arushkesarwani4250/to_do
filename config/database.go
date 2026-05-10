package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	connStr := "user=postgres password=SSaraswati9@ dbname=todo_app sslmode=disable"

	var err error

	DB, err = sql.Open("postgres", connStr)

	err = DB.Ping()
	if err != nil {
		log.Fatalf("database is not responding :%v ", err)
	}
	fmt.Println("database connected successfully")

}
