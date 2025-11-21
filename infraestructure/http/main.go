package main

import (
	"log"
	"net/http"

	"pedidos/practica/infraestructure/http/handlers"
)

func main() {
	http.HandleFunc("/health", handlers.HealthCheck)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
