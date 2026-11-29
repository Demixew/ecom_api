package main

import (
	"log"
	"net/http"
	"time"

	"github.com/demixew/ecom_api/internal/products"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

type api struct {
	config config
}

func (a *api) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger) // TODO: понять разницу между middleware.Logger() & middleware.Logger, а то не вдупляю
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Timeout(time.Second * 60))
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Something."))
	})
	ps := products.NewService()
	ph := products.NewHandler(ps)
	r.Get("/products", ph.ListProducts)

	// http.ListenAndServe(a.config.addr, r)
	return r
}

func (a *api) run(h http.Handler) error {
	s := &http.Server{
		Addr:         a.config.addr,
		Handler:      h,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server is awake on %s", a.config.addr)

	return s.ListenAndServe()
}
