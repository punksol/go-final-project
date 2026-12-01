package main

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

const defaultPort = "7540"
const webDir = "./web"

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}
	r := chi.NewRouter()

	r.Handle("/*", http.FileServer(http.Dir(webDir)))

	err := http.ListenAndServe(":"+port, r)
	if err != nil {
		panic(err)
	}
}
