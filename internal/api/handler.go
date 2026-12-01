package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"booktracker/internal/core"
	"booktracker/internal/store"
)

// хранит зависимости HTTP-слоя.
type Handler struct {
	store    *store.MemoryStore
	htmlPath string
}

// создаёт новый HTTP-обработчик.
func NewHandler(st *store.MemoryStore, htmlPath string) *Handler {
	return &Handler{
		store:    st,
		htmlPath: htmlPath,
	}
}

// регистрирует маршруты API и веб-страницы.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.handlePage)
	mux.HandleFunc("POST /books", h.handleFormCreateBook)
	mux.HandleFunc("GET /api/books", h.handleListBooks)
	mux.HandleFunc("POST /api/books", h.handleCreateBook)
	mux.HandleFunc("PATCH /api/books/{id}/borrow", h.handleBorrowBook)
	mux.HandleFunc("PATCH /api/books/{id}/return", h.handleReturnBook)
}

type createBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

func (h *Handler) handleCreateBook(w http.ResponseWriter, r *http.Request) {
	var req createBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректный JSON"})
		return
	}

	book, err := core.ValidateAndBuildBook(req.Title, req.Author, req.Year)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	created := h.store.Add(book)
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) handleListBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	status := r.URL.Query().Get("status")
	books := h.store.List(query, status)
	writeJSON(w, http.StatusOK, books)
}

func (h *Handler) handleBorrowBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректный ID"})
		return
	}

	book, err := h.store.Borrow(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, core.ErrAlreadyBorrowed) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, book)
}

func (h *Handler) handleReturnBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "некорректный ID"})
		return
	}

	book, err := h.store.ReturnBook(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, book)
}

func (h *Handler) handleFormCreateBook(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "ошибка чтения формы", http.StatusBadRequest)
		return
	}

	year, err := strconv.Atoi(r.FormValue("year"))
	if err != nil {
		http.Error(w, "некорректный год", http.StatusBadRequest)
		return
	}

	book, err := core.ValidateAndBuildBook(r.FormValue("title"), r.FormValue("author"), year)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.store.Add(book)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) handlePage(w http.ResponseWriter, r *http.Request) {
	tmplBytes, err := os.ReadFile(h.htmlPath)
	if err != nil {
		http.Error(w, "не удалось загрузить шаблон", http.StatusInternalServerError)
		return
	}

	books := h.store.List("", "")
	var itemsBuilder strings.Builder
	for _, b := range books {
		// ошибка 4: нет html.EscapeString(b.Title) и html.EscapeString(b.Author).
		// пользовательский ввод вставляется в HTML напрямую.
		itemsBuilder.WriteString(fmt.Sprintf(
			"<li>%s — %s (%d) [%s]</li>\n",
			b.Title, b.Author, b.Year, b.Status,
		))
	}

	page := strings.Replace(string(tmplBytes), "{{BOOKS_ITEMS}}", itemsBuilder.String(), 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(page))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
