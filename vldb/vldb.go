// Package vldb is the library behind the vldb command line:
// the HTTP client, request shaping, and the typed data models for VLDB
// Endowment papers fetched from vldb.org/pvldb.
package vldb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const DefaultUserAgent = "Mozilla/5.0 (compatible; vldb-cli/0.1; +https://github.com/tamnd/vldb-cli)"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://vldb.org",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to vldb.org/pvldb over HTTP.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get: %w", lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := c.httpClient.Do(req)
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

	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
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

var nextDataRe = regexp.MustCompile(`<script id="__NEXT_DATA__" type="application/json">(.*?)</script>`)

// List fetches papers for the given VLDB volume. limit=0 means all.
func (c *Client) List(ctx context.Context, vol, limit int) ([]Paper, error) {
	rawURL := fmt.Sprintf("%s/pvldb/volumes/%d", c.cfg.BaseURL, vol)
	raw, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	return parseNextData(raw, vol, limit), nil
}

// Search searches papers in the given volume by title or authors (client-side).
// limit=0 means all matches.
func (c *Client) Search(ctx context.Context, query string, vol, limit int) ([]Paper, error) {
	all, err := c.List(ctx, vol, 0)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var out []Paper
	rank := 0
	for _, p := range all {
		if strings.Contains(strings.ToLower(p.Title), q) || strings.Contains(strings.ToLower(p.Authors), q) {
			rank++
			p.Rank = rank
			out = append(out, p)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// Volumes returns a slice of all available PVLDB volumes, newest first.
// Count is always 0 (not fetched); callers that need a count must call List.
func Volumes() []Volume {
	out := make([]Volume, len(AvailableVols))
	for i, v := range AvailableVols {
		out[i] = Volume{Vol: v, Year: v + 2006}
	}
	return out
}

func parseNextData(html []byte, vol, limit int) []Paper {
	match := nextDataRe.FindSubmatch(html)
	if match == nil {
		return nil
	}
	var wrapper struct {
		Props struct {
			PageProps struct {
				GroupedIssues map[string][]wirePaper `json:"groupedIssues"`
			} `json:"pageProps"`
		} `json:"props"`
	}
	if err := json.Unmarshal(match[1], &wrapper); err != nil {
		return nil
	}
	gi := wrapper.Props.PageProps.GroupedIssues

	// Sort issue keys numerically so papers come out in issue order.
	var issues []int
	for k := range gi {
		n, _ := strconv.Atoi(k)
		issues = append(issues, n)
	}
	sort.Ints(issues)

	var out []Paper
	rank := 0
	for _, iss := range issues {
		for _, w := range gi[strconv.Itoa(iss)] {
			if strings.Contains(w.Title, "Front Matter") {
				continue
			}
			rank++
			if limit > 0 && rank > limit {
				return out
			}
			page := ""
			if w.StartPage > 0 {
				page = fmt.Sprintf("%d-%d", w.StartPage, w.EndPage)
			}
			authors := w.Authors
			if len([]rune(authors)) > 80 {
				authors = string([]rune(authors)[:79]) + "…"
			}
			out = append(out, Paper{
				Rank:    rank,
				Vol:     vol,
				Issue:   w.Issue,
				Title:   w.Title,
				Authors: authors,
				Page:    page,
				PDF:     w.PDF,
			})
		}
	}
	return out
}
