package main

import (
	"encoding/json"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"
)

func draw(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Dishes   []string `json:"dishes"`
		Previous string   `json:"previous"`
	}
	body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, 64<<10))
	if err != nil {
		http.Error(writer, "Cannot read menu (64 KiB limit)", http.StatusRequestEntityTooLarge)
		return
	}
	if json.Unmarshal(body, &input) != nil {
		http.Error(writer, "Invalid menu", http.StatusBadRequest)
		return
	}

	seen := make(map[string]bool)
	var choices []string
	previous := strings.TrimSpace(input.Previous)
	for _, name := range input.Dishes {
		dish := strings.TrimSpace(name)
		if dish == "" || seen[dish] {
			continue
		}
		seen[dish] = true
		if dish != previous {
			choices = append(choices, dish)
		}
	}
	if len(seen) == 0 {
		http.Error(writer, "Empty menu", http.StatusBadRequest)
		return
	}
	if len(choices) == 0 {
		choices = append(choices, previous)
	}
	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(map[string]string{"dish": choices[rand.IntN(len(choices))]})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, "index.html")
	})
	mux.HandleFunc("GET /healthz", func(writer http.ResponseWriter, request *http.Request) {
		io.WriteString(writer, "ok")
	})
	mux.HandleFunc("POST /api/draw", draw)
	server := http.Server{Addr: ":8080", Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(server.ListenAndServe())
}
