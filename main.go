package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Profile struct {
	FirstName string `json:"first_name"`
	Email     string `json:"email"`
	LastName  string `json:"last_name"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/profile", profileHandler)

	fmt.Println("Server starting on port 8080...")

	http.ListenAndServe(":8080", mux)
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		response := Profile{FirstName: "Paul", Email: "pmofrancisco@yahoo.com", LastName: "Francisco"}
		json.NewEncoder(w).Encode(response)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

}
