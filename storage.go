package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Game struct {
	ID       int
	UserID   int
	Title    string
	Genre    string
	Platform string
	Status   string
	Rating   float64 //out of 5
	Image    string
}

func printGame(game Game) {
	fmt.Println(game.Title, "-", game.Status, "-", game.Rating)
}

func findGame(games []Game, id int) (Game, error) {
	for _, game := range games {
		if game.ID == id {
			return game, nil
		}
	}
	return Game{}, fmt.Errorf("game with id %d not found", id) //Game{} means return empty game
}

func saveGames(games []Game) error {
	data, err := json.MarshalIndent(games, "", " ") //data has the gamess in json format
	if err != nil {
		return err
	}
	err2 := os.WriteFile("games.json", data, 0644)
	return err2
}

func loadGames() ([]Game, error) {
	data, err := os.ReadFile("games.json")
	if err != nil {
		if os.IsNotExist(err) {
			return []Game{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []Game{}, nil
	}
	var games []Game
	err2 := json.Unmarshal(data, &games)
	return games, err2

}

func loadGamesDB(userID int) ([]Game, error) {
	rows, err := db.Query("SELECT id, user_id, title, genre, platform, status, rating, image FROM games WHERE user_id = ?", userID)
	if err != nil {
		fmt.Println("Error when loading games from DB")
		return []Game{}, err
	}
	defer rows.Close() // closes rows so when functions end so i dont have memory leaks
	games := []Game{}
	for rows.Next() {
		var game Game
		rows.Scan(&game.ID, &game.UserID, &game.Title, &game.Genre, &game.Platform, &game.Status, &game.Rating, &game.Image)
		games = append(games, game)
	}
	return games, nil
}

func saveGameDB(game Game) error {
	_, err := db.Exec("INSERT INTO games (user_id, title, genre, platform, status, rating, image) VALUES (?, ?, ?, ?, ?, ?, ?)",
		game.UserID, game.Title, game.Genre, game.Platform, game.Status, game.Rating, game.Image)
	fmt.Println("Save error:", err)
	return err
}

var errGameNotFound = errors.New("game not found")

// deleteGameDB only deletes the game if it belongs to the user.
func deleteGameDB(id, userID int) error {
	res, err := db.Exec("DELETE FROM games WHERE id = ? AND user_id = ?", id, userID)
	return checkGameChanged(res, err)
}

// updateGameDB only updates the game if it belongs to the user.
func updateGameDB(id, userID int, status string, rating float64) error {
	res, err := db.Exec("UPDATE games SET status = ?, rating = ? WHERE id = ? AND user_id = ?", status, rating, id, userID)
	return checkGameChanged(res, err)
}

func checkGameChanged(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errGameNotFound
	}
	return nil
}

func clearDB() error {
	_, err := db.Exec("DELETE FROM games")
	return err
}
