package database

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// InitDB initialise la connexion à la base de données SQLite
func InitDB(dataSourceName string) error {
	var err error
	DB, err = sql.Open("sqlite3", dataSourceName+"?_journal_mode=WAL&_timeout=5000&_busy_timeout=5000")
	if err != nil {
		return err
	}

	// Configuration du pool de connexions
	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxLifetime(time.Hour)

	if err = DB.Ping(); err != nil {
		return err
	}

	log.Println("Connexion à la base de données établie")
	return nil
}

// CloseDB ferme la connexion à la base de données
func CloseDB() {
	if DB != nil {
		DB.Close()
		log.Println("Connexion à la base de données fermée")
	}
}
