package store

import (
	"errors"
	"sync"

	"booktracker/internal/core"
)

var ErrNotFound = errors.New("книга не найдена")

// MemoryStore — потокобезопасное хранилище книг в оперативной памяти.
type MemoryStore struct {
	mu     sync.Mutex
	nextID int
	books  []core.Book
}

// NewMemoryStore создаёт пустое хранилище.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID: 1,
		books:  make([]core.Book, 0),
	}
}

// Add добавляет книгу, если такой ещё нет в хранилище, и присваивает ей уникальный ID.
func (s *MemoryStore) Add(b core.Book) (core.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.books {
		if core.IsSameBook(existing, b) {
			return core.Book{}, core.ErrDuplicateBook
		}
	}

	b.ID = s.nextID
	s.nextID++
	s.books = append(s.books, b)
	return b, nil
}

// List возвращает книги с учётом фильтра по строке поиска и статусу.
func (s *MemoryStore) List(query, status string) []core.Book {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]core.Book, 0)
	for _, b := range s.books {
		if core.MatchesFilter(b, query, status) {
			result = append(result, b)
		}
	}
	return result
}

// Borrow выдаёт книгу по ID.
func (s *MemoryStore) Borrow(id int) (core.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, b := range s.books {
		if b.ID == id {
			updated, err := core.Borrow(b)
			if err != nil {
				return core.Book{}, err
			}
			s.books[i] = updated
			return updated, nil
		}
	}
	return core.Book{}, ErrNotFound
}

// ReturnBook принимает возврат книги по ID.
func (s *MemoryStore) ReturnBook(id int) (core.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, b := range s.books {
		if b.ID == id {
			updated, err := core.ReturnBook(b)
			if err != nil {
				return core.Book{}, err
			}
			s.books[i] = updated
			return updated, nil
		}
	}
	return core.Book{}, ErrNotFound
}
