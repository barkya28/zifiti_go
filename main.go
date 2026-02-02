// Zifiti - Go backend (converted from zfship C++ / zf.cxx).
// Reference: DMM_PROD dmmsite front, DMM_DEV src/zfship.
package main

import (
	"fmt"
	"net/http"
	"zifiti/internal/config"
	"zifiti/internal/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()
	auth := handlers.NewAuthHandler(cfg)
	greet := handlers.NewGreetHandler(cfg)
	priceLab := handlers.NewPriceLabHandler(cfg)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// API routes (mirror zfship act= query param)
	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", auth.ValidateLogin)
		r.Post("/auth/logout", auth.Logout)
		r.Get("/greet", greet.Greet)
		r.Get("/act/priceLab", priceLab.PriceLab)
		r.Get("/act/reachinLab", priceLab.PriceLab)
		r.Get("/act/produceLab", priceLab.PriceLab)
		r.Post("/act/priceLab", priceLab.PriceLab)
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := ":" + cfg.Port
	fmt.Printf("zifiti backend listening on %s\n", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		panic(err)
	}
}
