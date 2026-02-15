package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
)

var validKey string = ""

type Response struct {
	Key string `json:"key"`
}

type PullResponse struct {
	Result string `json:"result"`
}

func generateKuji() string {
	results := []string{"大吉", "中吉", "小吉", "末吉", "凶"}
	return results[rand.Intn(len(results))]
}

func generateRandomKey() string {
	return fmt.Sprintf("%04d", rand.Intn(10000))
}

func main() {

	http.HandleFunc("/get/key", func(w http.ResponseWriter, r *http.Request) {
		validKey = generateRandomKey()
		response := Response{Key: validKey}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)

	})

	http.HandleFunc("/pull", func(w http.ResponseWriter, r *http.Request) {

		key := r.URL.Query().Get("key")

		var response PullResponse

		if validKey != "" && key == validKey {
			response = PullResponse{Result: generateKuji()}
		} else {
			response = PullResponse{Result: "Invalid key"}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)

	})

	fmt.Println("Server is running on port 8080...")
	http.ListenAndServe(":8080", nil)
}
