package main

import (
	"bank-system/handler"
	"bank-system/storage"
	"bank-system/worker"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	store := storage.NewStorage()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool := worker.NewPool(store, 4)
	pool.Start(ctx)
	h := handler.NewHandler(store, pool)
	mux := http.NewServeMux()
	h.Register(mux)

	// Serve the frontend from ./frontend. API routes above take precedence.
	mux.Handle("/", http.FileServer(http.Dir("./frontend")))

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	go func() {
		log.Println("Bank System started at http://localhost:8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	pool.Stop()
	log.Println("server stopped")
}
