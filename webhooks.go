package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"slices"
	"sync"
)

//go:embed static
var staticFiles embed.FS

var indexTmpl = template.Must(template.ParseFS(staticFiles, "static/index.html"))

const webhooksFile = "webhooks.json"

type webhookStore struct {
	mu   sync.RWMutex
	URLs []string `json:"urls"`
}

var store = &webhookStore{}

func loadWebhooks() {
	data, err := os.ReadFile(webhooksFile)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("webhooks: read file: %v", err)
		}
		return
	}
	if err := json.Unmarshal(data, store); err != nil {
		log.Printf("webhooks: parse file: %v", err)
	}
}

func saveWebhooks() {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		log.Printf("webhooks: marshal: %v", err)
		return
	}
	if err := os.WriteFile(webhooksFile, data, 0644); err != nil {
		log.Printf("webhooks: write file: %v", err)
	}
}

func notifyWebhooks() {
	store.mu.RLock()
	urls := make([]string, len(store.URLs))
	copy(urls, store.URLs)
	store.mu.RUnlock()

	payload, _ := json.Marshal(map[string]string{
		"text": "☕ Coffee is ready! Come get it!",
	})

	for _, u := range urls {
		go func(url string) {
			resp, err := http.Post(url, "application/json", bytes.NewReader(payload))
			if err != nil {
				log.Printf("webhooks: POST %s: %v", url, err)
				return
			}
			resp.Body.Close()
			if resp.StatusCode >= 300 {
				log.Printf("webhooks: POST %s returned %d", url, resp.StatusCode)
			}
		}(u)
	}
}

func startWebServer() {
	loadWebhooks()

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/webhooks/add", handleAdd)
	http.HandleFunc("/webhooks/remove", handleRemove)

	log.Println("webhooks: web UI on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("webhooks: server: %v", err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	store.mu.RLock()
	urls := make([]string, len(store.URLs))
	copy(urls, store.URLs)
	store.mu.RUnlock()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := indexTmpl.Execute(w, map[string]any{"URLs": urls}); err != nil {
		log.Printf("webhooks: render template: %v", err)
	}
}

func handleAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u := r.FormValue("url")
	if u == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	store.mu.Lock()
	if slices.Contains(store.URLs, u) {
		store.mu.Unlock()
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	store.URLs = append(store.URLs, u)
	store.mu.Unlock()
	saveWebhooks()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u := r.FormValue("url")
	store.mu.Lock()
	filtered := store.URLs[:0]
	for _, existing := range store.URLs {
		if existing != u {
			filtered = append(filtered, existing)
		}
	}
	store.URLs = filtered
	store.mu.Unlock()
	saveWebhooks()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

