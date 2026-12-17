package repository

import (
	"database/sql"
	"errors"
	"strings"

	"library/internal/models"
)

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) Create(book *models.Book) error {
	_, err := r.db.Exec(
		`INSERT INTO books (id, title, author, isbn, year, quantity, available, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		book.ID, book.Title, book.Author, book.ISBN, book.Year, book.Quantity, book.Available, book.Status,
	)
	return err
}

func (r *BookRepository) GetByID(id string) (*models.Book, error) {
	row := r.db.QueryRow(`SELECT id, title, author, isbn, year, quantity, available, status FROM books WHERE id = ?`, id)
	var b models.Book
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Quantity, &b.Available, &b.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BookRepository) List(author, title, status, q string, limit, offset int) ([]models.Book, int, error) {
	where := []string{}
	args := []interface{}{}

	if author != "" {
		where = append(where, "author LIKE ?")
		args = append(args, "%"+author+"%")
	}
	if title != "" {
		where = append(where, "title LIKE ?")
		args = append(args, "%"+title+"%")
	}
	if q != "" {
		where = append(where, "(title LIKE ? OR author LIKE ?)")
		args = append(args, "%"+q+"%", "%"+q+"%")
	}
	if status != "" {
		where = append(where, "status = ?")
		args = append(args, status)
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM books`+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT id, title, author, isbn, year, quantity, available, status FROM books` + whereClause + ` ORDER BY title LIMIT ? OFFSET ?`
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	books := []models.Book{}
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.Quantity, &b.Available, &b.Status); err != nil {
			return nil, 0, err
		}
		books = append(books, b)
	}
	return books, total, rows.Err()
}

func (r *BookRepository) Update(book *models.Book) error {
	_, err := r.db.Exec(
		`UPDATE books SET title = ?, author = ?, isbn = ?, year = ?, quantity = ?, available = ?, status = ? WHERE id = ?`,
		book.Title, book.Author, book.ISBN, book.Year, book.Quantity, book.Available, book.Status, book.ID,
	)
	return err
}

func (r *BookRepository) DecrementAvailable(id string) error {
	_, err := r.db.Exec(
		`UPDATE books SET available = available - 1, status = CASE WHEN available - 1 > 0 THEN 'Available' ELSE 'Issued' END WHERE id = ? AND available > 0`,
		id,
	)
	return err
}

func (r *BookRepository) IncrementAvailable(id string) error {
	_, err := r.db.Exec(
		`UPDATE books SET available = CASE WHEN available + 1 > quantity THEN quantity ELSE available + 1 END, status = 'Available' WHERE id = ?`,
		id,
	)
	return err
}

func (r *BookRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM books WHERE id = ?`, id)
	return err
}