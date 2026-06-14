// Package mlxtend is the library behind the mlx command line:
// the HTTP client, request shaping, and the typed data models for
// mlxtend (https://rasbt.github.io/mlxtend/).
//
// The Client fetches the sitemap and parses doc entries using only the
// standard library. No key or account is required.
package mlxtend

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to the mlxtend docs server.
const DefaultUserAgent = "mlx/dev (+https://github.com/tamnd/mlxtend-cli)"

// Config holds constructor parameters for Client.
type Config struct {
	// BaseURL is the root of the mlxtend docs site. Override in tests.
	BaseURL   string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
	UserAgent string
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://rasbt.github.io/mlxtend",
		Rate:      200 * time.Millisecond,
		Retries:   5,
		Timeout:   30 * time.Second,
		UserAgent: DefaultUserAgent,
	}
}

// Client talks to the mlxtend docs site over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultConfig().BaseURL
	}
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Doc is one documentation page from the mlxtend site.
type Doc struct {
	// Rank is the 1-based position in the listing.
	Rank     int    `json:"rank"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Module   string `json:"module"`
	URL      string `json:"url"`
}

// Docs fetches the sitemap and returns all user_guide docs. If limit > 0 at
// most that many results are returned.
func (c *Client) Docs(ctx context.Context, limit int) ([]Doc, error) {
	url := strings.TrimRight(c.cfg.BaseURL, "/") + "/sitemap.xml"
	body, err := c.get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("fetch sitemap: %w", err)
	}
	docs := parseDocs(string(body), c.cfg.BaseURL)
	if limit > 0 && limit < len(docs) {
		docs = docs[:limit]
	}
	return docs, nil
}

// Search returns docs whose title, category, or module contains query
// (case-insensitive substring match). If limit > 0 at most that many matches
// are returned.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Doc, error) {
	all, err := c.Docs(ctx, 0)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var out []Doc
	for _, d := range all {
		if strings.Contains(strings.ToLower(d.Title), q) ||
			strings.Contains(strings.ToLower(d.Category), q) ||
			strings.Contains(strings.ToLower(d.Module), q) {
			out = append(out, d)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// parseDocs parses the sitemap XML and returns Doc records for every
// user_guide entry. It uses only stdlib string scanning — no XML parser.
// Each URL has the form:
//
//	<base>/user_guide/<category>/<name>/
func parseDocs(xml, baseURL string) []Doc {
	base := strings.TrimRight(baseURL, "/")
	prefix := base + "/user_guide/"

	var docs []Doc
	rank := 1
	rest := xml
	for {
		locStart := strings.Index(rest, "<loc>")
		if locStart < 0 {
			break
		}
		rest = rest[locStart+5:]
		locEnd := strings.Index(rest, "</loc>")
		if locEnd < 0 {
			break
		}
		loc := strings.TrimSpace(rest[:locEnd])
		rest = rest[locEnd+6:]

		if !strings.HasPrefix(loc, prefix) {
			continue
		}

		// Strip base + "/user_guide/"
		rel := strings.TrimPrefix(loc, prefix)
		rel = strings.Trim(rel, "/")

		// Expect exactly "category/name"
		slash := strings.Index(rel, "/")
		if slash < 0 {
			continue
		}
		categorySeg := rel[:slash]
		name := rel[slash+1:]
		// Reject nested paths (shouldn't exist but be safe)
		if strings.Contains(name, "/") {
			continue
		}

		category := categoryLabel(categorySeg)
		title := nameToTitle(name)

		docs = append(docs, Doc{
			Rank:     rank,
			Title:    title,
			Category: category,
			Module:   "mlxtend." + categorySeg,
			URL:      loc,
		})
		rank++
	}
	return docs
}

// categoryLabel converts a URL path segment into a human-readable category.
func categoryLabel(seg string) string {
	labels := map[string]string{
		"classifier":        "Classifier",
		"cluster":           "Cluster",
		"data":              "Data",
		"evaluate":          "Evaluate",
		"feature_extraction": "Feature Extraction",
		"feature_selection": "Feature Selection",
		"file_io":           "File I/O",
		"frequent_patterns": "Frequent Patterns",
		"math":              "Math",
		"plotting":          "Plotting",
		"preprocessing":     "Preprocessing",
		"regressor":         "Regressor",
		"text":              "Text",
		"utils":             "Utils",
	}
	if l, ok := labels[seg]; ok {
		return l
	}
	// Fallback: title-case the segment.
	words := strings.Split(strings.ReplaceAll(seg, "_", " "), " ")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// nameToTitle converts a URL name segment into a human-readable title.
// Examples: "PrincipalComponentAnalysis" -> "PrincipalComponentAnalysis"
// "one-hot_encoding" -> "one-hot_encoding" (kept as-is, already readable)
func nameToTitle(name string) string {
	// Replace hyphens and underscores with spaces for display.
	title := strings.ReplaceAll(name, "-", " ")
	title = strings.ReplaceAll(title, "_", " ")
	// Trim extra spaces.
	return strings.TrimSpace(title)
}

// ─── HTTP helpers ─────────────────────────────────────────────────────────────

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/xml,application/xml,text/html")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
