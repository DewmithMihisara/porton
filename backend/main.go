// Porton — local development port manager
//
// Usage:
//
//	go run main.go            # listens on :8080
//	PORT=3000 go run main.go  # override with env var
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/user/porton/api"
	"github.com/user/porton/apps"
	"github.com/user/porton/ports"
	"github.com/user/porton/utils"
)

func main() {
	// ── configuration ────────────────────────────────────────────────────────
	// Listen address for the REST API server.
	// Override with the PORT environment variable if needed.
	listenAddr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		listenAddr = ":" + p
	}

	// ── dependency wiring ────────────────────────────────────────────────────
	// AppManager keeps track of every running process.
	manager := apps.NewAppManager()

	// PortAllocator hands out free ports from the 9000–9999 range.
	allocator := ports.NewPortAllocator(ports.DefaultPortStart, ports.DefaultPortEnd)

	// Router registers all REST endpoints and injects the dependencies.
	router := api.NewRouter(manager, allocator)

	// ── HTTP server ──────────────────────────────────────────────────────────
	server := &http.Server{
		Addr:         listenAddr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start the server in a goroutine so the main goroutine can listen for
	// shutdown signals without blocking.
	serverErr := make(chan error, 1)
	go func() {
		utils.Infof("Porton API listening on http://localhost%s", listenAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- fmt.Errorf("server error: %w", err)
		}
	}()

	// ── graceful shutdown ────────────────────────────────────────────────────
	// Wait for SIGINT (Ctrl-C) or SIGTERM (Docker / systemd stop).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		utils.Infof("received signal %s — shutting down", sig)
	case err := <-serverErr:
		utils.Errorf(err.Error())
		os.Exit(1)
	}

	// Give in-flight requests up to 10 seconds to complete.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		utils.Errorf("graceful shutdown failed: %v", err)
		os.Exit(1)
	}

	utils.Info("server stopped cleanly")
}
