package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite", "games.db")
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS games (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id  INTEGER,
    title    TEXT,
    genre    TEXT,
    platform TEXT,
    status   TEXT,
    rating   REAL,
    image    TEXT
)`)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE,
    password TEXT
	)`)
	if err != nil {
		return err
	}
	return err
}
