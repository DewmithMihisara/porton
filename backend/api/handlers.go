package api

import (
	"encoding/json"
	"net/http"

	"github.com/user/porton/apps"
	"github.com/user/porton/ports"
	"github.com/user/porton/utils"
)

// Handlers groups the shared dependencies needed by every HTTP handler.
// Using a struct receiver keeps handler functions out of package-level state
// and makes unit testing straightforward.
type Handlers struct {
	manager   *apps.AppManager
	allocator *ports.PortAllocator
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// writeJSON encodes v as JSON and writes it to w with the given HTTP status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		utils.Errorf("writeJSON encode error: %v", err)
	}
}

// writeError sends a standard JSON error body: {"error": "..."}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ─── handlers ────────────────────────────────────────────────────────────────

// GetUsedPorts handles GET /ports
// Returns the list of ports currently held by running apps.
//
// Response 200: {"ports": [9000, 9001, ...]}
func (h *Handlers) GetUsedPorts(w http.ResponseWriter, r *http.Request) {
	ports := h.manager.UsedPorts()
	writeJSON(w, http.StatusOK, map[string]any{"ports": ports})
}

// GetFreePort handles GET /free-port
// Asks the PortAllocator for the next free port in the managed range.
//
// Response 200: {"port": 9003}
// Response 503: if no port is available
func (h *Handlers) GetFreePort(w http.ResponseWriter, r *http.Request) {
	port, err := h.allocator.Next()
	if err != nil {
		utils.Errorf("GetFreePort: %v", err)
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"port": port})
}

// runRequest is the expected JSON body for POST /run.
type runRequest struct {
	Name    string `json:"name"`    // unique app identifier
	Command string `json:"command"` // shell command to execute
}

// RunApp handles POST /run
// Starts a new managed app process.  A free port is auto-assigned and injected
// as the PORT environment variable so well-behaved apps can pick it up.
//
// Request body: {"name": "myapp", "command": "python -m http.server"}
// Response 201: the created App object
// Response 400: bad request / validation error
// Response 409: app with that name is already running
// Response 500: process could not be launched
func (h *Handlers) RunApp(w http.ResponseWriter, r *http.Request) {
	var req runRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Name == "" || req.Command == "" {
		writeError(w, http.StatusBadRequest, "name and command are required")
		return
	}

	// Auto-assign a free port for this app
	port, err := h.allocator.Next()
	if err != nil {
		utils.Errorf("RunApp port allocation failed: %v", err)
		writeError(w, http.StatusServiceUnavailable, "no free port available")
		return
	}

	app, err := h.manager.Start(req.Name, req.Command, port)
	if err != nil {
		utils.Errorf("RunApp start failed: %v", err)
		status := http.StatusInternalServerError
		if isConflict(err) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, app)
}

// stopRequest is the expected JSON body for POST /stop.
type stopRequest struct {
	Name string `json:"name"` // name of the app to stop
}

// StopApp handles POST /stop
// Terminates the named app and removes it from the registry.
//
// Request body: {"name": "myapp"}
// Response 200: {"message": "app myapp stopped"}
// Response 400: missing name
// Response 404: app not found
// Response 500: could not kill process
func (h *Handlers) StopApp(w http.ResponseWriter, r *http.Request) {
	var req stopRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	if err := h.manager.Stop(req.Name); err != nil {
		utils.Errorf("StopApp: %v", err)
		status := http.StatusInternalServerError
		if isNotFound(err) {
			status = http.StatusNotFound
		}
		writeError(w, status, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "app " + req.Name + " stopped"})
}

// ListApps handles GET /apps
// Returns all running apps with their name, PID, port, and start time.
//
// Response 200: [{"name":"myapp","pid":1234,"port":9000,"start_time":"..."},...]
func (h *Handlers) ListApps(w http.ResponseWriter, r *http.Request) {
	appList := h.manager.List()
	// Return an empty JSON array instead of null when there are no apps
	if appList == nil {
		appList = []*apps.App{}
	}
	writeJSON(w, http.StatusOK, appList)
}

// ─── error classification helpers ────────────────────────────────────────────

// isConflict returns true when err indicates the app name is already taken.
func isConflict(err error) bool {
	return containsSubstring(err.Error(), "already running")
}

// isNotFound returns true when err indicates the app name was not found.
func isNotFound(err error) bool {
	return containsSubstring(err.Error(), "not found")
}

func containsSubstring(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub ||
		len(s) > 0 && findSubstring(s, sub))
}

func findSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
