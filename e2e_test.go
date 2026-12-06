package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"booktracker/internal/api"
	"booktracker/internal/store"
)

func TestAddBookFormAndCheckListE2E(t *testing.T) {
	st := store.NewMemoryStore()
	h := api.NewHandler(st, "web/index.html")
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Отправляем форму добавления книги (включая потенциально опасную строку с <script>)
	formData := url.Values{
		"title":  {"<script>alert(1)</script>Чистый код"},
		"author": {"Роберт Мартин"},
		"year":   {"2008"},
	}

	resp, err := srv.Client().PostForm(srv.URL+"/books", formData)
	if err != nil {
		t.Fatalf("ошибка отправки формы: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ожидался статус 200 после редиректа, получен %d", resp.StatusCode)
	}

	htmlBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ошибка чтения HTML: %v", err)
	}
	htmlStr := string(htmlBytes)

	// Проверяем, что название появилось в списке
	if !strings.Contains(htmlStr, "Чистый код") {
		t.Fatalf("добавленная книга не найдена на странице:\n%s", htmlStr)
	}

	// Проверяем, что служебная метка [available] не отображается в списке на странице
	if strings.Contains(htmlStr, "[available]") {
		t.Fatalf("на странице не должно отображаться [available]:\n%s", htmlStr)
	}

	// Парсим HTML-дерево и проверяем, что <script> НЕ появился как отдельный элемент <script>
	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		t.Fatalf("ошибка парсинга HTML: %v", err)
	}

	var hasScriptTag bool
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "script" {
			hasScriptTag = true
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	if hasScriptTag {
		t.Fatalf("обнаружен неэкранированный тег <script> в HTML (XSS-уязвимость)")
	}
}
