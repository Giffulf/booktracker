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
)

// описывает книгу в библиотеке.
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
	Status string `json:"status"`
}

// убирает пробелы по краям и сжимает множественные пробелы внутри.
// ошибка 1: убираются только пробелы по краям, внутренние множественные пробелы не сжимаются в один.
func NormalizeTitle(raw string) string {
	return strings.TrimSpace(raw)
}

// проверяет входные данные и создаёт новую книгу со статусом "available".
func ValidateAndBuildBook(title, author string, year int) (Book, error) {
	normTitle := NormalizeTitle(title)
	normAuthor := strings.TrimSpace(author)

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

// переводит книгу в статус "borrowed".
// ошибка 2: отсутствует проверка if b.Status == StatusBorrowed, поэтому книгу можно выдать повторно.
func Borrow(b Book) (Book, error) {
	b.Status = StatusBorrowed
	return b, nil
}

// возвращает книгу в библиотеку (статус "available").
func ReturnBook(b Book) (Book, error) {
	if b.Status != StatusBorrowed {
		return b, ErrNotBorrowed
	}
	b.Status = StatusAvailable
	return b, nil
}

// проверяет, подходит ли книга под поисковый запрос и фильтр по статусу.
func MatchesFilter(b Book, query, status string) bool {
	if status != "" && status != "all" && b.Status != status {
		return false
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return true
	}
	// ошибка 3: поиск чувствителен к регистру (нет приведения к нижнему регистру).
	return strings.Contains(b.Title, q) || strings.Contains(b.Author, q)
}
