package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"

	"library/internal/middleware"
	"library/internal/models"
	"library/internal/repository"
)

type IssueHandler struct {
	bookRepo  *repository.BookRepository
	userRepo  *repository.UserRepository
	issueRepo *repository.IssueRepository
}

func NewIssueHandler(bookRepo *repository.BookRepository, userRepo *repository.UserRepository, issueRepo *repository.IssueRepository) *IssueHandler {
	return &IssueHandler{bookRepo: bookRepo, userRepo: userRepo, issueRepo: issueRepo}
}

func (h *IssueHandler) Issue(w http.ResponseWriter, r *http.Request) {
	var req models.CreateIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.BookID == "" {
		writeError(w, http.StatusBadRequest, "book_id is required")
		return
	}

	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if claims.Role != "admin" {
		req.UserID = claims.UserID
	}
	if req.UserID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	book, err := h.bookRepo.GetByID(req.BookID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch book")
		return
	}
	if book == nil {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}
	if book.Available <= 0 {
		writeError(w, http.StatusConflict, "book is not available")
		return
	}

	user, err := h.userRepo.GetByID(req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch user")
		return
	}
	if user == nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	now := time.Now().UTC()
	issue := &models.Issue{
		ID:        uuid.NewString(),
		BookID:    req.BookID,
		UserID:    req.UserID,
		IssueDate: now.Format(time.RFC3339),
		DueDate:   now.AddDate(0, 0, 14).Format(time.RFC3339),
	}
	if err := h.issueRepo.Create(issue); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create issue")
		return
	}
	if err := h.bookRepo.DecrementAvailable(book.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update book availability")
		return
	}
	writeJSON(w, http.StatusCreated, issue)
}

func (h *IssueHandler) Return(w http.ResponseWriter, r *http.Request) {
	var req models.ReturnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.BookID == "" {
		writeError(w, http.StatusBadRequest, "book_id is required")
		return
	}

	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if claims.Role != "admin" {
		req.UserID = claims.UserID
	}
	if req.UserID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	issue, err := h.issueRepo.GetActiveByBookAndUser(req.BookID, req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch issue")
		return
	}
	if issue == nil {
		writeError(w, http.StatusNotFound, "active issue not found")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if err := h.issueRepo.SetReturnDate(issue.ID, now); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update issue")
		return
	}
	if err := h.bookRepo.IncrementAvailable(req.BookID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update book availability")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "returned"})
}