package db

import (
	"database/sql"
	"errors"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT '',
	title VARCHAR(32) NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	repeat VARCHAR(128) NOT NULL DEFAULT ''
	);
	CREATE INDEX index_date ON scheduler (date)`

type TodoDB struct {
	db *sql.DB
}

func (t *TodoDB) Close() error {
	return t.db.Close()
}

func createTodoTable(db *sql.DB) error {
	_, err := db.Exec(schema)
	return err
}

func Init(dbFile string) (*TodoDB, error) {
	var install bool
	_, err := os.Stat(dbFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			install = true
		} else {
			return nil, err
		}
	}

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, err
	}

	if install {
		err = createTodoTable(db)
		if err != nil {
			db.Close()
			return nil, err
		}
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &TodoDB{db: db}, nil
}
