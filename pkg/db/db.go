package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `
	CREATE TABLE scheduler (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date CHAR(8) NOT NULL DEFAULT "",
		title VARCHAR(256) NOT NULL DEFAULT "",
		comment TEXT ,
		repeat VARCHAR(128) NOT NULL DEFAULT ""
	);

	CREATE INDEX idx_date ON scheduler (date);
`

var db *sql.DB

func Init(dbFile string) error {

	envDb := os.Getenv("TODO_DBFILE")

	if envDb != "" {
		dbFile = envDb
	}

	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	}

	db, err = sql.Open("sqlite", dbFile+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if install {
		log.Println("database does not exist, creating schema")
		_, err = db.Exec(schema)
		if err != nil {
			db.Close()
			db = nil
			return fmt.Errorf("create database schema: %w", err)
		}

	}

	log.Println("database file:", dbFile)

	return nil
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}
