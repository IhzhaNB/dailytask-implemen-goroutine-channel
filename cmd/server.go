package cmd

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func APIServer(route *chi.Mux) {
	port := ":8080"
	fmt.Printf("🚀 Server running on port %s\n", port)

	if err := http.ListenAndServe(port, route); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
