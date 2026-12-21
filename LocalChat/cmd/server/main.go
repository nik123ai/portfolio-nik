package main

import (
	"context"
	"log"
	"net/http"

	"localchat/internal/chat"

	"localchat/internal/handlers"

	"localchat/internal/storage"
)

func main() {
	//storage
	store := storage.NewMemoryStorage()
	//hub
	hub := chat.NewHub(store)
	//hub in goroutine
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go hub.Run(ctx)
	//handler
	handler := handlers.NewHandler(store, hub)

	//mutex
	mux := http.NewServeMux()

	mux.HandleFunc("/messages", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetMessage(w, r)
		case http.MethodPost:
			handler.SendMessage(w, r)
		default:
			http.Error(w, "Метод не подтвержден", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/health", handler.Health)

	//start http-server
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Local chat server started at :8080")
	err := server.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		log.Println("Server error", err)
	}

}
