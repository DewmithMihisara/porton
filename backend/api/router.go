// Package api wires together HTTP routes and their handlers.
package api

import (
	"net/http"

	"github.com/user/porton/apps"
	"github.com/user/porton/ports"
)

// NewRouter builds and returns an http.ServeMux with all application routes
// registered.  Dependencies (AppManager, PortAllocator) are injected here so
// handlers remain stateless and easily testable.
func NewRouter(manager *apps.AppManager, allocator *ports.PortAllocator) http.Handler {
	h := &Handlers{
		manager:   manager,
		allocator: allocator,
	}

	mux := http.NewServeMux()

	// --- Port endpoints ---
	// GET /ports      → list ports currently in use by running apps
	mux.HandleFunc("GET /ports", h.GetUsedPorts)

	// GET /free-port  → ask the allocator for the next available port
	mux.HandleFunc("GET /free-port", h.GetFreePort)

	// --- App lifecycle endpoints ---
	// POST /run       → start a new app process
	mux.HandleFunc("POST /run", h.RunApp)

	// POST /stop      → stop a running app by name
	mux.HandleFunc("POST /stop", h.StopApp)

	// GET /apps       → list all running apps with their metadata
	mux.HandleFunc("GET /apps", h.ListApps)

	return mux
}
