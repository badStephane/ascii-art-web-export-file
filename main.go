package main

import (
	"fmt"
	"log"
	"net/http"
	"webart/handlers"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/ascii-art", handlers.CreateAsciiHandler)

	fileserver := http.FileServer(http.Dir("./static/"))
	// fileserver := http.FileServer(http.FS()("./static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileserver))

	fmt.Printf("starting server on http://localhost:8080\n")
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}