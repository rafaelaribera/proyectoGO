package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"gofrontend/internal/web"
)

func main() {
	addr := getEnv("FRONTEND_ADDR", ":3000")
	apiBase := getEnv("API_BASE_URL", "http://localhost:8080")

	mux := chi.NewRouter()
	mux.Use(middleware.RequestID)
	mux.Use(middleware.RealIP)
	mux.Use(middleware.Logger)
	mux.Use(middleware.Recoverer)

	// Handlers
	h := web.NewHandler(apiBase)

	mux.Get("/", h.Home)
	mux.Get("/products", h.ProductsPage)
	mux.Get("/movements", h.MovementsPage)

	// Static files
	fileServer := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/*", http.StripPrefix("/static", fileServer))

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("Front-end listening on %s (API: %s)", addr, apiBase)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
