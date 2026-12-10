package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("GET /joke", makeNewJoke)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
