package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper(); r := httptest.NewRequest(method, path, strings.NewReader(body)); w := httptest.NewRecorder(); h.ServeHTTP(w, r); return w
}
func TestLifecycleAndClickStats(t *testing.T) {
	s := &Store{links: make(map[string]Link)}
	created := request(t, s, http.MethodPost, "/links", `{"url":"https://example.test/path"}`)
	if created.Code != http.StatusCreated { t.Fatalf("create status %d: %s", created.Code, created.Body) }
	var link Link; if err := json.Unmarshal(created.Body.Bytes(), &link); err != nil { t.Fatal(err) }
	if link.Code == "" { t.Fatal("missing short code") }
	redirect := request(t, s, http.MethodGet, "/"+link.Code, "")
	if redirect.Code != http.StatusFound || redirect.Header().Get("Location") != link.URL { t.Fatalf("redirect: %d %q", redirect.Code, redirect.Header().Get("Location")) }
	stats := request(t, s, http.MethodGet, "/links/"+link.Code+"/stats", "")
	var got Link; if err := json.Unmarshal(stats.Body.Bytes(), &got); err != nil { t.Fatal(err) }; if got.Clicks != 1 { t.Fatalf("click count=%d", got.Clicks) }
	if list := request(t, s, http.MethodGet, "/links", ""); list.Code != http.StatusOK || !strings.Contains(list.Body.String(), link.Code) { t.Fatalf("list: %d %s", list.Code, list.Body) }
	if deleted := request(t, s, http.MethodDelete, "/links/"+link.Code, ""); deleted.Code != http.StatusNoContent { t.Fatalf("delete: %d", deleted.Code) }
	if missing := request(t, s, http.MethodGet, "/"+link.Code, ""); missing.Code != http.StatusNotFound { t.Fatalf("deleted redirect: %d", missing.Code) }
}
func TestRejectsInvalidURLAndMalformedJSON(t *testing.T) {
	s := &Store{links: make(map[string]Link)}
	for _, body := range []string{`{"url":"javascript:alert(1)"}`, `{"url":"https://user:pass@example.test"}`, `{`} {
		w := request(t, s, http.MethodPost, "/links", body)
		if w.Code < 400 || w.Code >= 500 { t.Fatalf("expected 4xx for %s, got %d", body, w.Code) }
	}
}
func TestHealth(t *testing.T) {
	w := request(t, &Store{links: make(map[string]Link)}, http.MethodGet, "/health", "")
	if w.Code != http.StatusOK { t.Fatalf("health: %d", w.Code) }
}
