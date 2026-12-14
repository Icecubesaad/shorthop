package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type Link struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	Clicks    uint64    `json:"clicks"`
}
type Store struct {
	mu    sync.RWMutex
	links map[string]Link
}

type createRequest struct { URL string `json:"url"` }

func validURL(raw string) bool {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

func newCode() (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil { return "", err }
	return hex.EncodeToString(b[:]), nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func errorJSON(w http.ResponseWriter, status int, message string) { writeJSON(w, status, map[string]string{"error": message}) }

func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		if r.Method != http.MethodGet { errorJSON(w, http.StatusMethodNotAllowed, "method not allowed"); return }
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"}); return
	}
	if r.URL.Path == "/links" {
		s.collection(w, r); return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) == 2 && parts[0] == "links" && parts[1] != "" && parts[1] != "stats" {
		s.item(w, r, parts[1]); return
	}
	if len(parts) == 3 && parts[0] == "links" && parts[2] == "stats" && parts[1] != "" {
		s.stats(w, r, parts[1]); return
	}
	if len(parts) == 1 && parts[0] != "" {
		s.redirect(w, r, parts[0]); return
	}
	errorJSON(w, http.StatusNotFound, "not found")
}

func (s *Store) collection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields()
		var req createRequest
		if err := dec.Decode(&req); err != nil { errorJSON(w, http.StatusBadRequest, "invalid JSON request"); return }
		var extra any
		if err := dec.Decode(&extra); !errors.Is(err, io.EOF) { errorJSON(w, http.StatusBadRequest, "request must contain one JSON object"); return }
		req.URL = strings.TrimSpace(req.URL)
		if !validURL(req.URL) { errorJSON(w, http.StatusUnprocessableEntity, "url must be an absolute http or https URL without credentials"); return }
		code, err := newCode(); if err != nil { errorJSON(w, http.StatusInternalServerError, "could not create short code"); return }
		link := Link{Code: code, URL: req.URL, CreatedAt: time.Now().UTC()}
		s.mu.Lock(); s.links[code] = link; s.mu.Unlock()
		writeJSON(w, http.StatusCreated, link)
	case http.MethodGet:
		s.mu.RLock(); links := make([]Link, 0, len(s.links)); for _, v := range s.links { links = append(links, v) }; s.mu.RUnlock()
		sort.Slice(links, func(i, j int) bool { return links[i].CreatedAt.Before(links[j].CreatedAt) })
		writeJSON(w, http.StatusOK, links)
	default:
		w.Header().Set("Allow", "GET, POST"); errorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Store) item(w http.ResponseWriter, r *http.Request, code string) {
	if r.Method != http.MethodDelete { w.Header().Set("Allow", "DELETE"); errorJSON(w, http.StatusMethodNotAllowed, "method not allowed"); return }
	s.mu.Lock(); _, exists := s.links[code]; delete(s.links, code); s.mu.Unlock()
	if !exists { errorJSON(w, http.StatusNotFound, "link not found"); return }
	w.WriteHeader(http.StatusNoContent)
}
func (s *Store) stats(w http.ResponseWriter, r *http.Request, code string) {
	if r.Method != http.MethodGet { w.Header().Set("Allow", "GET"); errorJSON(w, http.StatusMethodNotAllowed, "method not allowed"); return }
	s.mu.RLock(); link, ok := s.links[code]; s.mu.RUnlock()
	if !ok { errorJSON(w, http.StatusNotFound, "link not found"); return }
	writeJSON(w, http.StatusOK, link)
}
func (s *Store) redirect(w http.ResponseWriter, r *http.Request, code string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead { w.Header().Set("Allow", "GET, HEAD"); errorJSON(w, http.StatusMethodNotAllowed, "method not allowed"); return }
	s.mu.Lock(); link, ok := s.links[code]; if ok { link.Clicks++; s.links[code] = link }; s.mu.Unlock()
	if !ok { errorJSON(w, http.StatusNotFound, "link not found"); return }
	http.Redirect(w, r, link.URL, http.StatusFound)
}

func main() {
	port := strings.TrimSpace(os.Getenv("PORT")); if port == "" { port = "8091" }
	if strings.ContainsAny(port, ":/ \t\r\n") { log.Fatal("PORT must be a port number") }
	s := &Store{links: make(map[string]Link)}
	log.Printf("ShortHop listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, s))
}
