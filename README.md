# 🎮 GLITCH_LOG — Game Backlog Manager

A full-stack game backlog manager built with **Go**, **SQLite**, and **vanilla JavaScript**. Manage your gaming library with a CLI tool and a web interface.

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat&logo=go)
![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat&logo=sqlite)
![JavaScript](https://img.shields.io/badge/JavaScript-F7DF1E?style=flat&logo=javascript&logoColor=black)

---

## Features

- **CLI tool** — add, list, update, delete and filter games from the terminal
- **REST API** — full CRUD API built with Go's standard `net/http` package
- **Web UI** — dark-themed dashboard with game covers fetched from the RAWG API
- **Authentication** — JWT-based login/register system with bcrypt password hashing
- **Per-user data** — each user sees only their own game backlog
- **SQLite storage** — persistent storage with no external database required

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go (net/http) |
| Database | SQLite (modernc.org/sqlite) |
| Auth | JWT (golang-jwt/jwt) + bcrypt |
| Frontend | HTML, CSS, JavaScript |
| Game Data | RAWG API |

---

## Project Structure

```
game-backlog/
├── main.go        # CLI entry point
├── api.go         # HTTP server and route handlers
├── auth.go        # JWT authentication and password hashing
├── cover.go       # Game covers from the RAWG API
├── db.go          # Database initialization
├── storage.go     # Database queries (CRUD)
└── web/
    ├── index.html # Main dashboard
    └── login.html # Login / Register page
```

---

## Getting Started

### Prerequisites
- Go 1.22+
- Git

### Installation

```bash
git clone https://github.com/CimC101/game_backlog.git
cd game_backlog
go mod download
```

### Environment variables

| Variable | Required | Description |
|----------|----------|-------------|
| `JWT_SECRET` | Yes | Signs the login tokens. At least 32 characters, e.g. from `openssl rand -hex 32` |
| `RAWG_API_KEY` | No | Key from [rawg.io/apidocs](https://rawg.io/apidocs). Without it, games have no covers |
| `PORT` | No | Defaults to `8080` |

### Run the web server

```bash
export JWT_SECRET=$(openssl rand -hex 32)
export RAWG_API_KEY=your-rawg-key
go run . server
```

Open `http://localhost:8080/login.html` in your browser.

### CLI Usage

```bash
# Add a game
go run . add "Elden Ring" "Action RPG" "PC"

# List all games
go run . list

# Filter by status
go run . list --status "Completed"

# Sort by rating
go run . list --rating

# Update a game
go run . update 1 status "Completed"
go run . update 1 rating 4.5

# Delete a game
go run . delete 1

# Clear all games
go run . clear
```

---

## API Endpoints

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | `/register` | Create account | ❌ |
| POST | `/login` | Login, returns JWT | ❌ |
| GET | `/games` | Get all games | ✅ |
| POST | `/games` | Add a game | ✅ |
| PUT | `/games/:id` | Update a game | ✅ |
| DELETE | `/games/:id` | Delete a game | ✅ |
| GET | `/cover?title=` | Find a game cover | ✅ |

Protected endpoints require `Authorization: Bearer <token>` header.

---

## Screenshots

> Web dashboard with game covers, status tracking, and per-user authentication.

---

## What I Learned

- Building a REST API in Go from scratch using only the standard library
- JWT authentication and secure password hashing with bcrypt
- SQLite database design and raw SQL queries in Go
- Connecting a vanilla JS frontend to a Go backend
- CLI argument parsing and file I/O in Go
