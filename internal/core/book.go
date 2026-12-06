package core

import (
	"errors"
	"strings"
)

const (
	StatusAvailable = "available"
	StatusBorrowed  = "borrowed"
)

var (
	ErrEmptyTitle      = errors.New("название книги не может быть пустым")
	ErrEmptyAuthor     = errors.New("автор не может быть пустым")
	ErrInvalidYear     = errors.New("некорректный год издания")
	ErrAlreadyBorrowed = errors.New("книга уже выдана")
	ErrNotBorrowed     = errors.New("книга не числится выданной")
	ErrDuplicateBook   = errors.New("такая книга уже существует в библиотеке")
)

// Book описывает книгу в библиотеке.
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
	Status string `json:"status"`
}

// collapseSpaces убирает пробелы по краям и сжимает множественные пробельные символы в один пробел.
func collapseSpaces(raw string) string {
	parts := strings.Fields(strings.TrimSpace(raw))
	return strings.Join(parts, " ")
}

// NormalizeTitle нормализует название книги: убирает крайние и сжимает внутренние пробелы.
func NormalizeTitle(raw string) string {
	return collapseSpaces(raw)
}

// ValidateAndBuildBook проверяет входные данные и создаёт новую книгу со статусом "available".
func ValidateAndBuildBook(title, author string, year int) (Book, error) {
	normTitle := NormalizeTitle(title)
	normAuthor := collapseSpaces(author)

	if normTitle == "" {
		return Book{}, ErrEmptyTitle
	}
	if normAuthor == "" {
		return Book{}, ErrEmptyAuthor
	}
	if year < 1000 || year > 2100 {
		return Book{}, ErrInvalidYear
	}

	return Book{
		Title:  normTitle,
		Author: normAuthor,
		Year:   year,
		Status: StatusAvailable,
	}, nil
}

// IsSameBook проверяет, совпадают ли две книги по названию и автору
// с учётом нормализации пробелов и регистра символов.
func IsSameBook(a, b Book) bool {
	titleA := strings.ToLower(collapseSpaces(a.Title))
	titleB := strings.ToLower(collapseSpaces(b.Title))
	authorA := strings.ToLower(collapseSpaces(a.Author))
	authorB := strings.ToLower(collapseSpaces(b.Author))

	return titleA == titleB && authorA == authorB
}

// Borrow переводит книгу в статус "borrowed", если она ещё не выдана.
func Borrow(b Book) (Book, error) {
	if b.Status == StatusBorrowed {
		return b, ErrAlreadyBorrowed
	}
	b.Status = StatusBorrowed
	return b, nil
}

// ReturnBook возвращает книгу в библиотеку (статус "available").
func ReturnBook(b Book) (Book, error) {
	if b.Status != StatusBorrowed {
		return b, ErrNotBorrowed
	}
	b.Status = StatusAvailable
	return b, nil
}

// MatchesFilter проверяет, подходит ли книга под поисковый запрос и фильтр по статусу.
func MatchesFilter(b Book, query, status string) bool {
	if status != "" && status != "all" && b.Status != status {
		return false
	}

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}

	titleLower := strings.ToLower(b.Title)
	authorLower := strings.ToLower(b.Author)
	return strings.Contains(titleLower, q) || strings.Contains(authorLower, q)
}
