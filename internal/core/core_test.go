package core

import (
	"errors"
	"testing"
)

func TestNormalizeTitle(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "обычное название",
			in:   "Мастер и Маргарита",
			want: "Мастер и Маргарита",
		},
		{
			name: "пробелы по краям",
			in:   "  Преступление и наказание  ",
			want: "Преступление и наказание",
		},
		{
			name: "множественные пробелы внутри и по краям",
			in:   "  Война    и   мир  ",
			want: "Война и мир",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeTitle(tc.in)
			if got != tc.want {
				t.Fatalf("NormalizeTitle(%q) = %q, ожидалось %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestBorrow(t *testing.T) {
	tests := []struct {
		name       string
		initial    Book
		wantStatus string
		wantErr    error
	}{
		{
			name: "успешная выдача доступной книги",
			initial: Book{
				ID:     1,
				Title:  "1984",
				Author: "Джордж Оруэлл",
				Year:   1949,
				Status: StatusAvailable,
			},
			wantStatus: StatusBorrowed,
			wantErr:    nil,
		},
		{
			name: "ошибка при повторной выдаче уже выданной книги",
			initial: Book{
				ID:     2,
				Title:  "Дюна",
				Author: "Фрэнк Герберт",
				Year:   1965,
				Status: StatusBorrowed,
			},
			wantStatus: StatusBorrowed,
			wantErr:    ErrAlreadyBorrowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Borrow(tc.initial)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Borrow() ошибка = %v, ожидалась %v", err, tc.wantErr)
			}
			if got.Status != tc.wantStatus {
				t.Fatalf("Borrow() статус = %q, ожидался %q", got.Status, tc.wantStatus)
			}
		})
	}
}

func TestMatchesFilter(t *testing.T) {
	book := Book{
		ID:     1,
		Title:  "Война и мир",
		Author: "Лев Толстой",
		Year:   1869,
		Status: StatusAvailable,
	}

	tests := []struct {
		name   string
		query  string
		status string
		want   bool
	}{
		{
			name:   "точное совпадение по подстроке",
			query:  "мир",
			status: "",
			want:   true,
		},
		{
			name:   "поиск без учёта регистра",
			query:  "война",
			status: "",
			want:   true,
		},
		{
			name:   "фильтр по несовпадающему статусу",
			query:  "",
			status: StatusBorrowed,
			want:   false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := MatchesFilter(book, tc.query, tc.status)
			if got != tc.want {
				t.Fatalf("MatchesFilter(query=%q, status=%q) = %v, ожидалось %v", tc.query, tc.status, got, tc.want)
			}
		})
	}
}

func TestIsSameBook(t *testing.T) {
	b1 := Book{Title: "Война и мир", Author: "Лев Толстой", Year: 1869}
	b2 := Book{Title: "  война   и   мир ", Author: "лев толстой", Year: 1980}
	b3 := Book{Title: "Анна Каренина", Author: "Лев Толстой", Year: 1877}

	if !IsSameBook(b1, b2) {
		t.Fatalf("ожидалось, что книги %+v и %+v будут распознаны как дубликат", b1, b2)
	}
	if IsSameBook(b1, b3) {
		t.Fatalf("ожидалось, что книги %+v и %+v будут считаться разными", b1, b3)
	}
}
