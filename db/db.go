package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		panic("Could not connect to database")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxOpenConns(5)

	createTables()
}

func createTables() {
	createTasksTable := `
	CREATE TABLE IF NOT EXISTS tasks (
		ID INTEGER PRIMARY KEY AUTOINCREMENT,
    	Title TEXT,
    	Description TEXT,
    	DueDate DATETIME,
    	PriorityLevel TEXT NOT NULL CHECK(PriorityLevel IN ('Low', 'Medium', 'High')),
    	Status TEXT NOT NULL CHECK(Status IN ('Pending', 'In-Progress', 'Completed'))
		)
	`

	_, err := DB.Exec(createTasksTable)
	if err != nil {
		fmt.Println(err)
		panic("Could not create database!")
	}
}
