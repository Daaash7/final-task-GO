package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT '',
	title VARCHAR(256) NOT NULL DEFAULT '',
	comment TEXT,
	repeat VARCHAR(128)
);

CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);
`

func Init(dbFile string) error {
	if envPath := os.Getenv("TODO_DBFILE"); envPath != "" {
		dbFile = envPath
	}

	_, err := os.Stat(dbFile)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("error checking the database file: %w", err)
	}

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("couldn't open the database: %w", err)
	}

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("couldn't connect to the database: %w", err)
	}

	_, err = DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("error creating the table: %w", err)
	}
	fmt.Println("the scheduler table is ready")

	return nil
}
