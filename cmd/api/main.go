package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {

	serverInfo := map[string]string{
		"name":    "secure-cloud-platform",
		"version": "1.0.0",
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(serverInfo)
	})

	log.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
