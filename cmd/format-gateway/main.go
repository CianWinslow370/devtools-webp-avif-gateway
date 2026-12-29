package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"devtools-format-gateway/internal/convert"
)

func main() {
	log.SetFlags(0)
	client := convert.NewClient("https://api.infrai.cc", os.Getenv("INFRAI_API_KEY"))
	bucket := os.Getenv("INFRAI_BUCKET")
	if bucket == "" {
		log.Fatal("INFRAI_BUCKET is required")
	}
	if os.Getenv("INFRAI_API_KEY") == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	if err := client.EnsureBucket(bucket); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/convert", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method must be POST", http.StatusMethodNotAllowed)
			return
		}
		var input convert.Request
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, err := client.Convert(input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
	log.Println("format gateway listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
