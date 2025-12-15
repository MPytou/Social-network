package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Connect() {
	var err error

	DB, err = sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal("Erreur de connexion à SQLite :", err)
	}

	// Crée les tables si elles n'existent pas
	createTables()
}

func createTables() {
	// Table utilisateurs
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT UNIQUE,
		password TEXT,
		username TEXT
	);`

	// Table posts
	postTable := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		author TEXT,
		content TEXT
	);`

	//Table messages
	messageTable := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sendID INTEGER,
		receiveID INTEGER,
		content TEXT,
		FOREIGN KEY (sendID) REFERENCES users(id),
		FOREIGN KEY (receiveID) REFERENCES users(id)
	);`

	DB.Exec(userTable)
	DB.Exec(postTable)
	DB.Exec(messageTable)
}
