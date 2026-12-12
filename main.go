package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("GET /joke", handleJoke)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
