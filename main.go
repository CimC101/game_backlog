package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <command>")
		return
	}

	err := initDB()
	if err != nil {
		fmt.Println("Error initializing DB:", err)
		return
	}

	if os.Args[1] == "add" {
		if len(os.Args) < 5 {
			fmt.Println("Usage : go run . add <title> <genre> <platform>")
			return
		}
		games, err := loadGamesDB(1)
		if err != nil {
			fmt.Println("Error loading games")
			return
		}
		added_game := Game{
			ID:       len(games) + 1,
			UserID:   1,
			Title:    os.Args[2],
			Genre:    os.Args[3],
			Platform: os.Args[4],
			Status:   "Not started",
			Rating:   0.0,
		}
		err = saveGameDB(added_game)
		if err != nil {
			fmt.Println("Error saving game")
			return
		}
		fmt.Println("Adding game...")
		printGame(added_game)

	} else if os.Args[1] == "list" {
		games, err := loadGamesDB(1)
		if err != nil {
			fmt.Println("An error has occured")
			return
		}
		if len(os.Args) > 2 && os.Args[2] == "--status" {
			status_filter := os.Args[3]
			for _, game := range games {
				if game.Status == status_filter {
					printGame(game)
				}
			}
		} else if len(os.Args) > 2 && os.Args[2] == "--rating" {
			sort.Slice(games, func(i, j int) bool {
				return games[i].Rating > games[j].Rating
			})
			for _, game := range games {
				printGame(game)
			}
		} else {
			fmt.Println("Listing games...")
			for _, game := range games {
				printGame(game)
			}
		}

	} else if os.Args[1] == "delete" {
		if len(os.Args) < 3 {
			fmt.Println("Wrong delete format")
			return
		}
		delete_num, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}
		err = deleteGameDB(delete_num, 1)
		if err != nil {
			fmt.Println("Error when deleting")
			return
		}
		fmt.Println("Game with id", delete_num, "has been removed!")

	} else if os.Args[1] == "update" {
		update_num, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Error in update")
			return
		}
		games, err := loadGamesDB(1)
		if err != nil {
			fmt.Println("Error loading games")
			return
		}
		// βρες το υπάρχον game
		var existing Game
		for _, g := range games {
			if g.ID == update_num {
				existing = g
			}
		}
		if os.Args[3] == "status" {
			existing.Status = os.Args[4]
		} else if os.Args[3] == "rating" {
			existing.Rating, err = strconv.ParseFloat(os.Args[4], 64)
		}
		err = updateGameDB(update_num, 1, existing.Status, existing.Rating)
		if err != nil {
			fmt.Println("Error in update")
		}
		fmt.Println("Game updated!")

	} else if os.Args[1] == "clear" {
		err = clearDB()
		if err != nil {
			fmt.Println("Error clearing DB")
			return
		}
		fmt.Println("Backlog cleared!")

	} else if os.Args[1] == "server" {
		startServer()

	} else {
		fmt.Println("Wrong format")
	}
}
