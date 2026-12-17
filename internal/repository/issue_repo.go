package repository

import (
	"database/sql"

	"library/internal/models"
)

type IssueRepository struct {
	db *sql.DB
}

func NewIssueRepository(db *sql.DB) *IssueRepository {
	return &IssueRepository{db: db}
}

func (r *IssueRepository) Create(issue *models.Issue) error {
	_, err := r.db.Exec(
		`INSERT INTO issues (id, book_id, user_id, issue_date, due_date, return_date) VALUES (?, ?, ?, ?, ?, ?)`,
		issue.ID, issue.BookID, issue.UserID, issue.IssueDate, issue.DueDate, issue.ReturnDate,
	)
	return err
}

func (r *IssueRepository) GetActiveByBookAndUser(bookID, userID string) (*models.Issue, error) {
	row := r.db.QueryRow(
		`SELECT id, book_id, user_id, issue_date, due_date, return_date FROM issues WHERE book_id = ? AND user_id = ? AND return_date IS NULL`,
		bookID, userID,
	)
	var i models.Issue
	err := row.Scan(&i.ID, &i.BookID, &i.UserID, &i.IssueDate, &i.DueDate, &i.ReturnDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *IssueRepository) GetActiveByBook(bookID string) (*models.Issue, error) {
	row := r.db.QueryRow(
		`SELECT id, book_id, user_id, issue_date, due_date, return_date FROM issues WHERE book_id = ? AND return_date IS NULL`,
		bookID,
	)
	var i models.Issue
	err := row.Scan(&i.ID, &i.BookID, &i.UserID, &i.IssueDate, &i.DueDate, &i.ReturnDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *IssueRepository) SetReturnDate(id, returnDate string) error {
	_, err := r.db.Exec(`UPDATE issues SET return_date = ? WHERE id = ?`, returnDate, id)
	return err
}

func (r *IssueRepository) ListActiveBooksByUser(userID string) ([]models.UserBook, error) {
	rows, err := r.db.Query(
		`SELECT b.id, b.title, b.author, b.isbn, b.year, i.issue_date, i.due_date
		 FROM issues i
		 JOIN books b ON b.id = i.book_id
		 WHERE i.user_id = ? AND i.return_date IS NULL
		 ORDER BY i.due_date`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := []models.UserBook{}
	for rows.Next() {
		var b models.UserBook
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.Year, &b.IssueDate, &b.DueDate); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

func (r *IssueRepository) HasActiveByBook(bookID string) (bool, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM issues WHERE book_id = ? AND return_date IS NULL`,
		bookID,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}