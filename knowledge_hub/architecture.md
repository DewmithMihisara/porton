# Porton — Backend Architecture

## Overview

The backend is a pure-Go HTTP server. No external packages. It owns three responsibilities:

1. **Port management** — scanning for free ports and handing them out
2. **Process management** — starting and stopping OS processes
3. **REST API** — exposing the above over HTTP for the frontend

---

## Package Map

```
backend/
├── main.go           Entry point. Wires dependencies, starts HTTP server, handles graceful shutdown.
├── go.mod            Module: github.com/user/porton  |  Go 1.22+
│
├── api/
│   ├── router.go     Registers all routes on net/http.ServeMux.
│   │                 Injects AppManager + PortAllocator into Handlers.
│   └── handlers.go   One method per endpoint. Reads JSON body, calls domain layer,
│                     writes JSON response. Error format: {"error": "..."}.
│
├── apps/
│   ├── app.go        App struct: name, pid, port, start_time, *exec.Cmd (unexported)
│   └── manager.go    AppManager: map[string]*App guarded by sync.RWMutex.
│                     Methods: Start, Stop, List, UsedPorts.
│
├── ports/
│   ├── scanner.go    IsPortInUse(port) — probes with net.Listen, works cross-platform.
│   │                 GetFreePort(start, end) — linear scan, returns first free.
│   └── allocator.go  PortAllocator — stateful, thread-safe. Remembers last handed-out
│                     port so consecutive calls don't rescan from zero.
│                     Constants: DefaultPortStart=9000, DefaultPortEnd=9999.
│
└── utils/
    └── logger.go     Info / Warn / Error / *f variants. Writes to stdout (errors to stderr).
                      Timestamp format: [2006-01-02 15:04:05].
```

---

## Key Design Decisions

| Decision | Reason |
|----------|--------|
| `net/http` only, no framework | Minimal RAM footprint; Fiber/Echo add ~10 MB |
| `os/exec` + `Cmd.Process.Kill()` | Cross-platform process kill (no OS-specific syscalls) |
| `sync.RWMutex` on AppManager | Many reads (list/poll), occasional writes (start/stop) |
| Port probe via `net.Listen` | More reliable than `ss`/`netstat`; works on all platforms |
| Wrap-around port allocator | Avoids re-scanning from 9000 on every request |

---

## HTTP Server Config (main.go)

- Default listen address: `:8080`
- Override: `PORT=<n> go run main.go`
- Timeouts: ReadTimeout 10s, WriteTimeout 10s, IdleTimeout 60s
- Graceful shutdown on SIGINT / SIGTERM (10s drain window)

---

## Extending

- **Add an endpoint** → add a method on `Handlers` in `api/handlers.go`, register it in `api/router.go`
- **Change port range** → edit `DefaultPortStart` / `DefaultPortEnd` in `ports/allocator.go`
- **Persistent state** → swap `AppManager.apps` map for a SQLite-backed store; the `Start`/`Stop`/`List` interface stays the same
