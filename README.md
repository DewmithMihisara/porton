# Porton — Local Dev Port Manager

A lightweight tool to manage multiple apps running on localhost. Porton auto-assigns free ports, tracks running processes, and exposes a clean REST API + web dashboard. Designed to be wrapped inside a Tauri desktop app.

---

## Project Structure

```
porton/
├── backend/          Go REST API server
│   ├── main.go
│   ├── go.mod
│   ├── api/          HTTP routes and handlers
│   ├── apps/         Process lifecycle (start, stop, list)
│   ├── ports/        Port scanner and allocator (range 9000–9999)
│   └── utils/        Logger
├── frontend/         Vanilla JS dashboard (no build tools)
│   ├── index.html
│   ├── style.css
│   └── app.js
├── assets/           Static assets
│   ├── logo_white.png   White logo — use on dark backgrounds
│   └── logo_black.png   Black logo — use on light backgrounds
└── knowledge_hub/    Reference docs for developers and AI assistants
```

---

## Quick Start

### 1 — Backend

**Requirements:** Go 1.22+

```bash
cd backend
go run main.go
```

The API starts on **http://localhost:8080** by default.
Override the port with an environment variable:

```bash
PORT=9090 go run main.go
```

### 2 — Frontend

No build step needed. Just open the file in a browser:

```
porton/frontend/index.html
```

> Make sure `API_BASE` in `frontend/app.js` matches the port the backend is running on (default: `http://localhost:9090`).

---

## REST API

All responses are JSON. Errors follow the format `{"error": "message"}`.

| Method | Endpoint      | Description                              |
|--------|---------------|------------------------------------------|
| GET    | `/apps`       | List all running apps                    |
| GET    | `/ports`      | List ports in use                        |
| GET    | `/free-port`  | Get next available port                  |
| POST   | `/run`        | Start an app `{name, command}`           |
| POST   | `/stop`       | Stop an app `{name}`                     |

**POST /run — request body:**
```json
{ "name": "my-api", "command": "npm start" }
```

**GET /apps — response:**
```json
[
  { "name": "my-api", "pid": 1234, "port": 9001, "start_time": "2026-03-31T10:00:00Z" }
]
```

---

## Frontend Dashboard

- **Running Apps** — table with name, port, uptime, Stop and Copy URL buttons
- **Start New App** — form with app name + shell command inputs
- API base URL is a single constant at the top of `app.js` — change it there if needed

---

## Design Goals

- Pure Go backend, zero external packages
- Vanilla JS frontend, zero frameworks, zero build tools
- Cross-platform: Windows, macOS, Linux
- Minimal RAM usage, fast startup
- Modular structure ready for Tauri desktop embedding and future HTTPS (mkcert)

---

## Roadmap

- [ ] HTTPS support via mkcert
- [ ] Reverse proxy integration
- [ ] Tauri desktop app wrapper
- [ ] Persistent app config (JSON or SQLite)
- [ ] Auto-restart on crash

---

## Maintenance

> **Update this README whenever a significant change is made:**
> new endpoints, changed ports, new folders, renamed commands, or architectural shifts.
> The goal is that anyone (or any AI assistant) can read this and understand the project without digging through code.
