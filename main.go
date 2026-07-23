package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	dbEndpoint := os.Getenv("DB_ENDPOINT")
	aiEndpoint := os.Getenv("AI_ENDPOINT")

	db, err := sql.Open("postgres", dbEndpoint)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	http.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		var n int
		err := db.QueryRow("SELECT 1").Scan(&n)
		if err != nil {
			http.Error(w, fmt.Sprintf("db error: %v", err), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int{"db_result": n})
	})

	http.HandleFunc("/predict", func(w http.ResponseWriter, r *http.Request) {
		resp, err := http.Get(aiEndpoint + "/api/predict")
		if err != nil {
			http.Error(w, fmt.Sprintf("ai error: %v", err), 500)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})

	log.Printf("conductor listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
