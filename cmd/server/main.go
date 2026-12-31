package main

import (
	"log"
	"net/http"

	"dz-saas-chatbot/internal"
)

func main() {
	app := internal.New()
	log.Println("Server on :8080")
	log.Fatal(http.ListenAndServe(":8080", app))
}
