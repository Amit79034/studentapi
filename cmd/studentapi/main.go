package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Amit7903/studentapi/internal/config"
	student "github.com/Amit7903/studentapi/internal/http/handlers"
	"github.com/Amit7903/studentapi/internal/storage/sqlite"
)

func main() {
	// Load configuration
	cfg := config.MustLoad()

	// Database setup
	db, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal("failed to initialize storage: ", err)
	}
	defer db.Db.Close()

	slog.Info("storage initialized",
		slog.String("env", cfg.Env),
		slog.String("version", "1.0.0"),
	)

	// Setup router
	router := http.NewServeMux()
	router.HandleFunc("POST /api/students", student.New(db))

	// Setup server
	server := http.Server{
		Addr:    cfg.HTTPServer.Addr,
		Handler: router,
	}

	// Listen for shutdown signals
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(done)

	// Start server
	go func() {
		slog.Info("server started", slog.String("address", server.Addr))

		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	<-done

	slog.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("server shutdown successfully")
}
