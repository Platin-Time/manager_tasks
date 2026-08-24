package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"prod/internal/database"
	"prod/internal/handlers"
	"prod/internal/middleware"
	"prod/internal/service"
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


	loggedMux := middleware.LoggerMiddleware(middleware.AuthMiddleware(mux))
	// loggedMux := middleware.LoggerMiddleware(mux)

	slog.Info("Server started")

	err = http.ListenAndServe("0.0.0.0:4000", loggedMux); if err != nil{
		panic(err)
	}



}