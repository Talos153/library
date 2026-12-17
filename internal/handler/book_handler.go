package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"library/internal/models"
	"library/internal/repository"
)

type BookHandler struct {
	repo      *repository.BookRepository
	issueRepo *repository.IssueRepository
}

func NewBookHandler(repo *repository.BookRepository, issueRepo *repository.IssueRepository) *BookHandler {
	return &BookHandler{repo: repo, issueRepo: issueRepo}
}

func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Title == "" || req.Author == "" || req.ISBN == "" || req.Year == 0 {
		writeError(w, http.StatusBadRequest, "title, author, isbn and year are required")
		return
	}
	if req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "quantity must be greater than 0")
		return
	}

	book := &models.Book{
		ID:        uuid.NewString(),
		Title:     req.Title,
		Author:    req.Author,
		ISBN:      req.ISBN,
		Year:      req.Year,
		Quantity:  req.Quantity,
		Available: req.Quantity,
		Status:    "Available",
	}
	if err := h.repo.Create(book); err != nil {
		writeError(w, http.StatusConflict, "could not create book: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, book)
}

func (h *BookHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	author := q.Get("author")
	title := q.Get("title")
	status := q.Get("status")
	search := q.Get("q")
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	books, total, err := h.repo.List(author, title, status, search, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list books")
		return
	}
	writeJSON(w, http.StatusOK, models.BookListResponse{
		Items:  books,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	})
}

func (h *BookHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	book, err := h.repo.GetByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch book")
		return
	}
	if book == nil {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	existing, err := h.repo.GetByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch book")
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "book not found")
		return
	}

	var req models.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Title != "" {
		existing.Title = req.Title
	}
	if req.Author != "" {
		existing.Author = req.Author
	}
	if req.ISBN != "" {
		existing.ISBN = req.ISBN
	}
	if req.Year != 0 {
		existing.Year = req.Year
	}

	if req.Quantity != nil {
		newQty := *req.Quantity
		if newQty < 0 {
			writeError(w, http.StatusBadRequest, "quantity cannot be negative")
			return
		}
		issued := existing.Quantity - existing.Available
		if newQty < issued {
			writeError(w, http.StatusBadRequest, "quantity cannot be less than number of issued copies")
			return
		}
		diff := newQty - existing.Quantity
		existing.Quantity = newQty
		existing.Available = existing.Available + diff
		if existing.Available > existing.Quantity {
			existing.Available = existing.Quantity
		}
	}

	if existing.Quantity == 0 {
		existing.Available = 0
		existing.Status = "Issued"
	} else if existing.Available > 0 {
		existing.Status = "Available"
	} else {
		existing.Status = "Issued"
	}

	if req.Status != "" {
		if req.Status != "Available" && req.Status != "Issued" {
			writeError(w, http.StatusBadRequest, "status must be Available or Issued")
			return
		}
		existing.Status = req.Status
	}

	if err := h.repo.Update(existing); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update book: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	existing, err := h.repo.GetByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch book")
		return
	}
	if existing == nil {
		writeError(w, http.StatusNotFound, "Книга не найдена")
		return
	}

	hasActive, err := h.issueRepo.HasActiveByBook(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check active issues")
		return
	}
	if hasActive {
		writeError(w, http.StatusConflict, "Нельзя удалить книгу если её взяли")
		return
	}

	if err := h.repo.Delete(id); err != nil {
		writeError(w, http.StatusInternalServerError, "Нельзя удалить книгу")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}