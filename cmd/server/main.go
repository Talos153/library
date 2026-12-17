package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"

	"library/internal/config"
	"library/internal/database"
	"library/internal/handler"
	"library/internal/middleware"
	"library/internal/models"
	"library/internal/repository"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		logger.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.Migrate(db, "migrations/001_init.sql"); err != nil {
		logger.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	bookRepo := repository.NewBookRepository(db)
	userRepo := repository.NewUserRepository(db)
	issueRepo := repository.NewIssueRepository(db)

	if err := ensureAdmin(userRepo, logger); err != nil {
		logger.Error("failed to ensure admin user", "error", err)
		os.Exit(1)
	}

	bookHandler := handler.NewBookHandler(bookRepo, issueRepo)
	userHandler := handler.NewUserHandler(userRepo, issueRepo)
	issueHandler := handler.NewIssueHandler(bookRepo, userRepo, issueRepo)
	authHandler := handler.NewAuthHandler(userRepo, cfg)

	r := mux.NewRouter()
	r.Use(middleware.Logger(logger))

	r.HandleFunc("/login", authHandler.Login).Methods("POST")
	r.HandleFunc("/register", authHandler.Register).Methods("POST")

	api := r.PathPrefix("").Subrouter()
	api.Use(middleware.Auth(cfg.JWTSecret))

	api.HandleFunc("/books", bookHandler.List).Methods("GET")
	api.HandleFunc("/books/{id}", bookHandler.GetByID).Methods("GET")
	api.HandleFunc("/users/{id}/books", userHandler.Books).Methods("GET")
	api.HandleFunc("/issues", issueHandler.Issue).Methods("POST")
	api.HandleFunc("/returns", issueHandler.Return).Methods("POST")

	admin := api.NewRoute().Subrouter()
	admin.Use(middleware.RequireAdmin)
	admin.HandleFunc("/books", bookHandler.Create).Methods("POST")
	admin.HandleFunc("/books/{id}", bookHandler.Update).Methods("PUT")
	admin.HandleFunc("/books/{id}", bookHandler.Delete).Methods("DELETE")
	admin.HandleFunc("/users", userHandler.Create).Methods("POST")

	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web")))

	addr := ":" + cfg.ServerPort
	logger.Info("server starting", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func ensureAdmin(userRepo *repository.UserRepository, logger *slog.Logger) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("1234"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	existing, err := userRepo.GetByEmail("admin@g.com")
	if err != nil {
		return err
	}

	if existing != nil {
		if err := userRepo.UpdatePasswordAndRole(existing.ID, string(hash), "admin"); err != nil {
			return err
		}
		logger.Info("default admin password reset", "email", "admin@g.com")
		return nil
	}

	admin := &models.User{
		ID:               uuid.NewString(),
		Name:             "admin",
		Email:            "admin@g.com",
		PasswordHash:     string(hash),
		Role:             "admin",
		RegistrationDate: time.Now().UTC().Format(time.RFC3339),
	}
	if err := userRepo.Create(admin); err != nil {
		return err
	}
	logger.Info("default admin created", "email", admin.Email)
	return nil
}