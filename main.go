package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/punksol/go-final-project/pkg/api"
	"github.com/punksol/go-final-project/pkg/db"
)

const defaultPort = "7540"
const webDir = "./web"
const dbName = "scheduler.db"

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}
	r := chi.NewRouter()

	r.Handle("/*", http.FileServer(http.Dir(webDir)))
	api.Init(r)

	dbPath := os.Getenv("TODO_DBFILE")
	if dbPath == "" {
		dbPath = dbName
	}
	
	db, err := db.Init(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = http.ListenAndServe(":"+port, r)
	if err != nil {
		panic(err)
	}

}
