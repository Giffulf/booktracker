package main

import (
	"log"
	"net/http"

	"booktracker/internal/api"
	"booktracker/internal/store"
)

func main() {
	st := store.NewMemoryStore()
	h := api.NewHandler(st, "web/index.html")

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	addr := ":8080"
	log.Printf("Сервер запущен на http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
