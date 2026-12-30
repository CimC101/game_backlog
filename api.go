package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
)

func startServer() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	err := loadJWTSecret()
	if err != nil {
		fmt.Println("Error starting server:", err)
		os.Exit(1)
	}

	err = initDB()
	if err != nil {
		fmt.Println("Error initializing DB:", err)
		return
	}
	http.HandleFunc("/register", handleRegister)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/games", handleGames)
	http.HandleFunc("/games/", handleOther)
	http.HandleFunc("/cover", handleCover)
	http.Handle("/", http.FileServer(http.Dir("./web")))
	fmt.Println("Server running on port", port)
	http.ListenAndServe(":"+port, nil)
}

func handleGames(w http.ResponseWriter, r *http.Request) {
	username, err := getTokenFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}
	userID, err := getUserID(username)
	if err != nil {
		http.Error(w, "User not found", 404)
		return
	}

	if r.Method == "GET" {
		games, err := loadGamesDB(userID)
		if err != nil {
			http.Error(w, "Error loading games", 500)
			return
		}
		data, err := json.MarshalIndent(games, "", " ")
		if err != nil {
			return
		}
		fmt.Fprintf(w, string(data))

	} else if r.Method == "POST" {
		var game Game
		body, err := io.ReadAll(r.Body)
		err = json.Unmarshal(body, &game)
		if err != nil {
			http.Error(w, "Error parsing game", 400)
			return
		}
		game.UserID = userID
		game.Status = "Not started"
		game.Rating = 0.0
		err = saveGameDB(game)
		if err != nil {
			http.Error(w, "Error saving game", 500)
			return
		}
		fmt.Fprintf(w, "Game added!")
	}
}

func handleOther(w http.ResponseWriter, r *http.Request) {
	username, err := getTokenFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}
	userID, err := getUserID(username)
	if err != nil {
		http.Error(w, "User not found", 404)
		return
	}
	idStr := r.URL.Path[len("/games/"):]
	id_num, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", 400)
		return
	}

	if r.Method == "DELETE" {
		err = deleteGameDB(id_num, userID)
		if err == errGameNotFound {
			http.Error(w, "Game not found", 404)
			return
		}
		if err != nil {
			http.Error(w, "Error deleting game", 500)
			return
		}
		fmt.Fprintf(w, "Game deleted!")

	} else if r.Method == "PUT" {
		var game Game
		body, err := io.ReadAll(r.Body)
		err = json.Unmarshal(body, &game)
		if err != nil {
			http.Error(w, "Error parsing game", 400)
			return
		}
		err = updateGameDB(id_num, userID, game.Status, game.Rating)
		if err == errGameNotFound {
			http.Error(w, "Game not found", 404)
			return
		}
		if err != nil {
			http.Error(w, "Error updating game", 500)
			return
		}
		fmt.Fprintf(w, "Game updated!")
	}
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var creds struct {
		Username string
		Password string
	}
	body, err := io.ReadAll(r.Body)
	err = json.Unmarshal(body, &creds)
	if err != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	err = registerUser(creds.Username, creds.Password)
	if err != nil {
		http.Error(w, "Username already exists", 400)
		return
	}
	fmt.Fprintf(w, "User registered!")
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	var creds struct {
		Username string
		Password string
	}
	body, err := io.ReadAll(r.Body)
	err = json.Unmarshal(body, &creds)
	if err != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	token, err := loginUser(creds.Username, creds.Password)
	if err != nil {
		http.Error(w, "Invalid credentials", 401)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"token": "%s"}`, token)
}
