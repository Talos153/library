package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"

	"library/internal/middleware"
	"library/internal/models"
	"library/internal/repository"
)

type UserHandler struct {
	repo      *repository.UserRepository
	issueRepo *repository.IssueRepository
}

func NewUserHandler(repo *repository.UserRepository, issueRepo *repository.IssueRepository) *UserHandler {
	return &UserHandler{repo: repo, issueRepo: issueRepo}
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "name, email and password are required")
		return
	}
	role := req.Role
	if role == "" {
		role = "user"
	}
	if role != "user" && role != "admin" {
		writeError(w, http.StatusBadRequest, "role must be user or admin")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	user := &models.User{
		ID:               uuid.NewString(),
		Name:             req.Name,
		Email:            req.Email,
		PasswordHash:     string(hash),
		Role:             role,
		RegistrationDate: time.Now().UTC().Format(time.RFC3339),
	}
	if err := h.repo.Create(user); err != nil {
		writeError(w, http.StatusConflict, "could not create user: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) Books(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if claims.Role != "admin" && claims.UserID != id {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	user, err := h.repo.GetByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch user")
		return
	}
	if user == nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	books, err := h.issueRepo.ListActiveBooksByUser(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list books")
		return
	}
	writeJSON(w, http.StatusOK, books)
}