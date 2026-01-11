package helpers

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/sirupsen/logrus"
)

func OpenDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "file:consumer_timetable.db")
	if err == nil {
		db.SetMaxOpenConns(1)
	}
	return db, err
}

func CloseDB(db *sql.DB) {
	err := db.Close()
	if err != nil {
		logrus.Errorf("error closing db : %s", err.Error())
	}
}

func InitDB() error {
	db, err := OpenDB()
	if err != nil {
		return err
	}
	defer CloseDB(db)

	scheme := `CREATE TABLE IF NOT EXISTS events (
		id VARCHAR(255) PRIMARY KEY NOT NULL UNIQUE,
		uid VARCHAR(255) NOT NULL,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		location VARCHAR(255),
		start DATETIME NOT NULL,
		end DATETIME NOT NULL,
		last_update DATETIME NOT NULL
	);`

	_, err = db.Exec(scheme)
	return err
}
