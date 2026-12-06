package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"booktracker/internal/core"
	"booktracker/internal/store"
)

func setupServer(t *testing.T) *httptest.Server {
	t.Helper()
	st := store.NewMemoryStore()
	htmlPath := filepath.Join("..", "..", "web", "index.html")
	h := NewHandler(st, htmlPath)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestBooksAPIFlow(t *testing.T) {
	srv := setupServer(t)
	client := srv.Client()

	// 1. Создание книги -> 201 Created
	body := []byte(`{"title":"Война и мир","author":"Лев Толстой","year":1869}`)
	resp, err := client.Post(srv.URL+"/api/books", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("ошибка POST /api/books: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("ожидался статус 201, получен %d", resp.StatusCode)
	}

	var created core.Book
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("ошибка декодирования ответа: %v", err)
	}
	if created.ID != 1 || created.Status != core.StatusAvailable {
		t.Fatalf("неожиданная книга: %+v", created)
	}

	// 2. Попытка добавить дубликат книги -> 409 Conflict
	dupResp, err := client.Post(srv.URL+"/api/books", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("ошибка POST /api/books (дубликат): %v", err)
	}
	defer dupResp.Body.Close()
	if dupResp.StatusCode != http.StatusConflict {
		t.Fatalf("ожидался статус 409 при добавлении дубликата, получен %d", dupResp.StatusCode)
	}

	// 3. Некорректные данные -> 400 Bad Request
	badBody := []byte(`{"title":"","author":"Автор","year":2020}`)
	badResp, err := client.Post(srv.URL+"/api/books", "application/json", bytes.NewReader(badBody))
	if err != nil {
		t.Fatalf("ошибка POST /api/books (bad): %v", err)
	}
	defer badResp.Body.Close()
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ожидался статус 400, получен %d", badResp.StatusCode)
	}

	// 4. Поиск без учёта регистра через GET /api/books?q=война -> 200 OK
	listResp, err := client.Get(srv.URL + "/api/books?q=%D0%B2%D0%BE%D0%B9%D0%BD%D0%B0")
	if err != nil {
		t.Fatalf("ошибка GET /api/books: %v", err)
	}
	defer listResp.Body.Close()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("ожидался статус 200, получен %d", listResp.StatusCode)
	}

	var found []core.Book
	if err := json.NewDecoder(listResp.Body).Decode(&found); err != nil {
		t.Fatalf("ошибка декодирования списка: %v", err)
	}
	if len(found) != 1 || found[0].Title != "Война и мир" {
		t.Fatalf("ожидалась 1 книга 'Война и мир', получено: %+v", found)
	}

	// 5. Первая выдача книги -> 200 OK
	borrowURL := fmt.Sprintf("%s/api/books/%d/borrow", srv.URL, created.ID)
	req1, _ := http.NewRequest(http.MethodPatch, borrowURL, nil)
	borrowResp1, err := client.Do(req1)
	if err != nil {
		t.Fatalf("ошибка первой выдачи: %v", err)
	}
	defer borrowResp1.Body.Close()
	if borrowResp1.StatusCode != http.StatusOK {
		t.Fatalf("ожидался статус 200 при первой выдаче, получен %d", borrowResp1.StatusCode)
	}

	// 6. Повторная выдача уже выданной книги -> 409 Conflict
	req2, _ := http.NewRequest(http.MethodPatch, borrowURL, nil)
	borrowResp2, err := client.Do(req2)
	if err != nil {
		t.Fatalf("ошибка второй выдачи: %v", err)
	}
	defer borrowResp2.Body.Close()
	if borrowResp2.StatusCode != http.StatusConflict {
		t.Fatalf("ожидался статус 409 при повторной выдаче, получен %d", borrowResp2.StatusCode)
	}
}
