package models

type Book struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	ISBN      string `json:"isbn"`
	Year      int    `json:"year"`
	Quantity  int    `json:"quantity"`
	Available int    `json:"available"`
	Status    string `json:"status"`
}

type User struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	Password         string `json:"password,omitempty"`
	PasswordHash     string `json:"-"`
	Role             string `json:"role"`
	RegistrationDate string `json:"registration_date"`
}

type Issue struct {
	ID         string  `json:"id"`
	BookID     string  `json:"book_id"`
	UserID     string  `json:"user_id"`
	IssueDate  string  `json:"issue_date"`
	DueDate    string  `json:"due_date"`
	ReturnDate *string `json:"return_date"`
}

type CreateBookRequest struct {
	Title    string `json:"title"`
	Author   string `json:"author"`
	ISBN     string `json:"isbn"`
	Year     int    `json:"year"`
	Quantity int    `json:"quantity"`
}

type UpdateBookRequest struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	ISBN      string `json:"isbn"`
	Year      int    `json:"year"`
	Quantity  *int   `json:"quantity"`
	Status    string `json:"status"`
}

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateIssueRequest struct {
	BookID string `json:"book_id"`
	UserID string `json:"user_id"`
}

type ReturnRequest struct {
	BookID string `json:"book_id"`
	UserID string `json:"user_id"`
}

type BookListResponse struct {
	Items  []Book `json:"items"`
	Total  int    `json:"total"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

type UserBook struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	ISBN      string `json:"isbn"`
	Year      int    `json:"year"`
	IssueDate string `json:"issue_date"`
	DueDate   string `json:"due_date"`
}