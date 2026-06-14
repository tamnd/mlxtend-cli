package mlxtend_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/mlxtend-cli/mlxtend"
)

// sitemapFor returns a minimal sitemap XML with locs rooted at base.
func sitemapFor(base string) string {
	b := strings.TrimRight(base, "/")
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
    <url><loc>%s/</loc></url>
    <url><loc>%s/CHANGELOG/</loc></url>
    <url><loc>%s/user_guide/classifier/Adaline/</loc></url>
    <url><loc>%s/user_guide/classifier/LogisticRegression/</loc></url>
    <url><loc>%s/user_guide/evaluate/accuracy_score/</loc></url>
    <url><loc>%s/user_guide/feature_extraction/PrincipalComponentAnalysis/</loc></url>
    <url><loc>%s/user_guide/preprocessing/minmax_scaling/</loc></url>
    <url><loc>%s/api_modules/mlxtend.classifier/Adaline/</loc></url>
</urlset>`, b, b, b, b, b, b, b, b)
}

func newTestServer(t *testing.T, baseURL string) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		// baseURL is the caller's expected base; use it to build locs.
		_ = baseURL
		_, _ = w.Write([]byte(sitemapFor(srv.URL + "/mlxtend")))
	}))
	return srv
}

// newFixedServer returns a test server that always serves body as-is.
func newFixedServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(body))
	}))
}

func clientFor(t *testing.T, srv *httptest.Server) *mlxtend.Client {
	t.Helper()
	cfg := mlxtend.DefaultConfig()
	cfg.BaseURL = srv.URL + "/mlxtend"
	cfg.Rate = 0
	return mlxtend.NewClient(cfg)
}

func TestDocsParsesSitemap(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	docs, err := c.Docs(context.Background(), 0)
	if err != nil {
		t.Fatalf("Docs: %v", err)
	}
	// Only user_guide entries, not api_modules or root pages — expect 5.
	if len(docs) != 5 {
		t.Errorf("got %d docs, want 5", len(docs))
		for _, d := range docs {
			t.Logf("  %d %s / %s", d.Rank, d.Category, d.Title)
		}
	}
}

func TestDocsFirstEntry(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	docs, err := c.Docs(context.Background(), 0)
	if err != nil {
		t.Fatalf("Docs: %v", err)
	}
	if len(docs) == 0 {
		t.Fatal("no docs returned")
	}
	first := docs[0]
	if first.Title != "Adaline" {
		t.Errorf("first title = %q, want %q", first.Title, "Adaline")
	}
	if first.Category != "Classifier" {
		t.Errorf("first category = %q, want %q", first.Category, "Classifier")
	}
	if first.Module != "mlxtend.classifier" {
		t.Errorf("first module = %q, want %q", first.Module, "mlxtend.classifier")
	}
	if !strings.Contains(first.URL, "/user_guide/classifier/Adaline/") {
		t.Errorf("first URL = %q does not contain expected path", first.URL)
	}
	if first.Rank != 1 {
		t.Errorf("first rank = %d, want 1", first.Rank)
	}
}

func TestDocsLimit(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	docs, err := c.Docs(context.Background(), 2)
	if err != nil {
		t.Fatalf("Docs: %v", err)
	}
	if len(docs) != 2 {
		t.Errorf("got %d docs with limit=2, want 2", len(docs))
	}
}

func TestSearchFilters(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	hits, err := c.Search(context.Background(), "accuracy", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits for 'accuracy', want 1", len(hits))
	}
	if len(hits) > 0 && hits[0].Title != "accuracy score" {
		t.Errorf("hit title = %q, want %q", hits[0].Title, "accuracy score")
	}
}

func TestSearchCaseInsensitive(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	hits, err := c.Search(context.Background(), "ADALINE", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits for 'ADALINE', want 1", len(hits))
	}
}

func TestSearchByCategory(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	hits, err := c.Search(context.Background(), "classifier", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 2 {
		t.Errorf("got %d hits for 'classifier', want 2", len(hits))
	}
}

func TestSearchByModule(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	hits, err := c.Search(context.Background(), "mlxtend.evaluate", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) != 1 {
		t.Errorf("got %d hits for 'mlxtend.evaluate', want 1", len(hits))
	}
}

func TestGetSendsUserAgent(t *testing.T) {
	called := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Header.Get("User-Agent") == "" {
			t.Error("no User-Agent header")
		}
		_, _ = w.Write([]byte(sitemapFor(srv.URL + "/mlxtend")))
	}))
	defer srv.Close()

	cfg := mlxtend.DefaultConfig()
	cfg.BaseURL = srv.URL + "/mlxtend"
	cfg.Rate = 0
	c := mlxtend.NewClient(cfg)

	_, err := c.Docs(context.Background(), 1)
	if err != nil {
		t.Fatalf("Docs: %v", err)
	}
	if !called {
		t.Error("handler never called")
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(sitemapFor(srv.URL + "/mlxtend")))
	}))
	defer srv.Close()

	cfg := mlxtend.DefaultConfig()
	cfg.BaseURL = srv.URL + "/mlxtend"
	cfg.Rate = 0
	cfg.Retries = 5
	c := mlxtend.NewClient(cfg)

	_, err := c.Docs(context.Background(), 0)
	if err != nil {
		t.Fatalf("Docs after retries: %v", err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

func TestUnderscoreTitle(t *testing.T) {
	srv := newTestServer(t, "")
	defer srv.Close()
	c := clientFor(t, srv)

	docs, err := c.Docs(context.Background(), 0)
	if err != nil {
		t.Fatalf("Docs: %v", err)
	}
	// "minmax_scaling" should become "minmax scaling"
	var found bool
	for _, d := range docs {
		if d.Title == "minmax scaling" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected title 'minmax scaling' not found in docs")
		for _, d := range docs {
			t.Logf("  title=%q", d.Title)
		}
	}
}

// TestDocsLive hits the real site and is skipped in short mode.
func TestDocsLive(t *testing.T) {
	if testing.Short() {
		t.Skip("live: skipped in short mode")
	}
	c := mlxtend.NewClient(mlxtend.DefaultConfig())
	docs, err := c.Docs(context.Background(), 10)
	if err != nil {
		t.Fatalf("Docs live: %v", err)
	}
	if len(docs) == 0 {
		t.Fatal("got 0 docs from live site")
	}
	t.Logf("live: got %d docs (capped at 10), first: %s / %s", len(docs), docs[0].Category, docs[0].Title)
}
