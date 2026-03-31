# Porton — API Reference

Base URL: `http://localhost:8080` (override with `PORT` env var)

All request and response bodies are `application/json`.
All errors follow the shape: `{"error": "description"}`.

---

## GET /apps

Returns all currently running apps.

**Response 200**
```json
[
  {
    "name":       "my-api",
    "pid":        4821,
    "port":       9003,
    "start_time": "2026-03-31T10:15:30Z"
  }
]
```

Returns an empty array `[]` (never `null`) when no apps are running.

---

## GET /ports

Returns only the port numbers of running apps.

**Response 200**
```json
{ "ports": [9003, 9004] }
```

---

## GET /free-port

Returns the next available port from the allocator's range (9000–9999).

**Response 200**
```json
{ "port": 9005 }
```

**Response 503** — all ports are occupied
```json
{ "error": "all ports in range 9000–9999 are in use" }
```

---

## POST /run

Starts a new app process. The backend auto-assigns a free port.

**Request body**
```json
{ "name": "my-api", "command": "npm start" }
```

| Field     | Type   | Required | Notes                        |
|-----------|--------|----------|------------------------------|
| `name`    | string | yes      | Unique identifier for the app |
| `command` | string | yes      | Shell command to execute      |

**Response 201** — created
```json
{
  "name":       "my-api",
  "pid":        4821,
  "port":       9003,
  "start_time": "2026-03-31T10:15:30Z"
}
```

**Response 400** — missing or invalid fields
```json
{ "error": "name and command are required" }
```

**Response 409** — name already in use
```json
{ "error": "app \"my-api\" is already running" }
```

**Response 503** — no free port available
```json
{ "error": "no free port available" }
```

---

## POST /stop

Terminates a running app and removes it from the registry.

**Request body**
```json
{ "name": "my-api" }
```

**Response 200**
```json
{ "message": "app my-api stopped" }
```

**Response 404** — app not found
```json
{ "error": "app \"my-api\" not found" }
```

---

## App Object Fields

| Field        | JSON key     | Type     | Description                          |
|--------------|--------------|----------|--------------------------------------|
| Name         | `name`       | string   | Unique app identifier                |
| PID          | `pid`        | int      | OS process ID                        |
| Port         | `port`       | int      | Assigned port (9000–9999 range)      |
| Start time   | `start_time` | ISO 8601 | UTC timestamp when process launched  |
