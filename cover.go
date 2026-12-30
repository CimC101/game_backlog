package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

var rawgURL = "https://api.rawg.io/api/games"

var rawgClient = &http.Client{Timeout: 10 * time.Second}

// handleCover finds a game cover on RAWG. The browser calls this endpoint
// instead of RAWG, so the API key stays on the server.
func handleCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	_, err := getTokenFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", 401)
		return
	}
	title := r.URL.Query().Get("title")
	if title == "" {
		http.Error(w, "Missing title", 400)
		return
	}
	image, err := findCover(title)
	if err != nil {
		http.Error(w, "Could not get cover", 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"image": image})
}

// findCover returns an empty string when no key is set or no game is found,
// so games can still be added without a cover.
func findCover(title string) (string, error) {
	key := os.Getenv("RAWG_API_KEY")
	if key == "" {
		return "", nil
	}
	params := url.Values{}
	params.Set("key", key)
	params.Set("search", title)
	params.Set("page_size", "1")

	res, err := rawgClient.Get(rawgURL + "?" + params.Encode())
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("RAWG returned status %d", res.StatusCode)
	}

	var data struct {
		Results []struct {
			BackgroundImage string `json:"background_image"`
		} `json:"results"`
	}
	err = json.NewDecoder(res.Body).Decode(&data)
	if err != nil {
		return "", err
	}
	if len(data.Results) == 0 {
		return "", nil
	}
	return data.Results[0].BackgroundImage, nil
}
