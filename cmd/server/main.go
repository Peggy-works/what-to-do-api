package main

import (
	"log"
	"net/http"

	"github.com/Peggy-works/what-to-do-api/internal/handlers" // imports your own package
)

func main() {
	// Route setup: when someone hits /health, call the HealthCheck function
	http.HandleFunc("/health", handlers.HealthCheck)

	port := "10000" // Render expects your service to listen on port 10000
	log.Printf("Server running on port %s", port)

	// Start the server
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
