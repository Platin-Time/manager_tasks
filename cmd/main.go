package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"prod/internal/database"
	"prod/internal/handlers"
	"prod/internal/middleware"
	"prod/internal/service"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	errar := godotenv.Load()
	if errar != nil {
		slog.Error("Error", "error:", errar)
	}

	databaseURL := os.Getenv("DB_URL")

	slog.Info("Database URL:", "url", databaseURL)
	slog.Info("Начало запуска")

	db, err := database.Connect(databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	// log.Println(db.DB)

	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	store := service.NewRepository(db)
	handler := handlers.NewHandler(store, databaseURL)
	
	mux := http.NewServeMux()
	mux.HandleFunc("/test", handler.Test)
	mux.HandleFunc("/register", handler.Register)
	mux.HandleFunc("/login", handler.Login)
	mux.HandleFunc("/task/update/{id}", handler.UpdateTask)
	mux.HandleFunc("/task/delete/{id}", handler.DaleteTask)
	mux.HandleFunc("/task/create", handler.CreateTask)
	mux.HandleFunc("/task/all", handler.GetAllTask)


	loggedMux := middleware.LoggerMiddleware(middleware.AuthMiddleware(mux))

	srv := &http.Server{
        Addr:         "0.0.0.0:4000",
        Handler:      loggedMux,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
    }

	go func() {
        log.Println("server starting on 4000")
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("server error: %v", err)
        }
    }()

	quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    log.Println("shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("server forced to shutdown: %v", err)
    }

    log.Println("server stopped")

}