package api

import (
	"github.com/go-chi/chi/v5"
)
func Init(r *chi.Mux){
	r.Get("/api/nextdate", NextDateHandler)
}