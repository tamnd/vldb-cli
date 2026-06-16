package vldb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/vldb-cli/vldb"
)

func makeHTML(papers []map[string]any) string {
	gi := map[string]any{"1": papers}
	wrapper := map[string]any{
		"props": map[string]any{
			"pageProps": map[string]any{
				"groupedIssues": gi,
			},
		},
	}
	b, _ := json.Marshal(wrapper)
	return fmt.Sprintf(`<html><script id="__NEXT_DATA__" type="application/json">%s</script></html>`, b)
}

func newTestServer(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
}

func TestList(t *testing.T) {
	papers := []map[string]any{
		{"issue": 1, "title": "A Storage Engine for Modern Hardware", "authors": "Alice Smith, Bob Jones", "pdf": "https://vldb.org/p/1.pdf", "start_page": 1, "end_page": 14},
		{"issue": 1, "title": "Learned Index Structures", "authors": "Carol Lee", "pdf": "https://vldb.org/p/2.pdf", "start_page": 15, "end_page": 28},
		{"issue": 1, "title": "Front Matter", "authors": "", "pdf": "", "start_page": 0, "end_page": 0},
		{"issue": 1, "title": "Query Optimization in Distributed Systems", "authors": "Dave Kim", "pdf": "https://vldb.org/p/3.pdf", "start_page": 29, "end_page": 42},
	}
	html := makeHTML(papers)
	srv := newTestServer(html)
	defer srv.Close()

	cfg := vldb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := vldb.NewClient(cfg)
	got, err := c.List(context.Background(), 17, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Front Matter should be filtered out: 3 real papers remain
	if len(got) != 3 {
		t.Fatalf("got %d papers, want 3", len(got))
	}
	if got[0].Title != "A Storage Engine for Modern Hardware" {
		t.Errorf("got[0].Title = %q", got[0].Title)
	}
	if got[1].Title != "Learned Index Structures" {
		t.Errorf("got[1].Title = %q", got[1].Title)
	}
	if got[2].Title != "Query Optimization in Distributed Systems" {
		t.Errorf("got[2].Title = %q", got[2].Title)
	}
	if got[0].Page != "1-14" {
		t.Errorf("got[0].Page = %q, want 1-14", got[0].Page)
	}
	if got[0].Vol != 17 {
		t.Errorf("got[0].Vol = %d, want 17", got[0].Vol)
	}
	if got[0].Rank != 1 {
		t.Errorf("got[0].Rank = %d, want 1", got[0].Rank)
	}
}

func TestListLimit(t *testing.T) {
	papers := []map[string]any{
		{"issue": 1, "title": "Paper One", "authors": "A", "pdf": "", "start_page": 1, "end_page": 10},
		{"issue": 1, "title": "Paper Two", "authors": "B", "pdf": "", "start_page": 11, "end_page": 20},
		{"issue": 1, "title": "Paper Three", "authors": "C", "pdf": "", "start_page": 21, "end_page": 30},
	}
	html := makeHTML(papers)
	srv := newTestServer(html)
	defer srv.Close()

	cfg := vldb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := vldb.NewClient(cfg)
	got, err := c.List(context.Background(), 17, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d papers with limit 2, want 2", len(got))
	}
}

func TestSearch(t *testing.T) {
	papers := []map[string]any{
		{"issue": 1, "title": "A Storage Engine for Modern Hardware", "authors": "Alice Smith", "pdf": "", "start_page": 1, "end_page": 14},
		{"issue": 1, "title": "Learned Index Structures", "authors": "Carol Lee", "pdf": "", "start_page": 15, "end_page": 28},
		{"issue": 1, "title": "Storage Layout Optimization", "authors": "Dave Kim", "pdf": "", "start_page": 29, "end_page": 42},
	}
	html := makeHTML(papers)
	srv := newTestServer(html)
	defer srv.Close()

	cfg := vldb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := vldb.NewClient(cfg)
	got, err := c.Search(context.Background(), "storage", 17, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d results for 'storage', want 2", len(got))
	}
	if got[0].Title != "A Storage Engine for Modern Hardware" {
		t.Errorf("got[0].Title = %q", got[0].Title)
	}
	if got[1].Title != "Storage Layout Optimization" {
		t.Errorf("got[1].Title = %q", got[1].Title)
	}
	// Ranks should restart at 1
	if got[0].Rank != 1 {
		t.Errorf("got[0].Rank = %d, want 1", got[0].Rank)
	}
	if got[1].Rank != 2 {
		t.Errorf("got[1].Rank = %d, want 2", got[1].Rank)
	}
}

func TestSearchByAuthor(t *testing.T) {
	papers := []map[string]any{
		{"issue": 1, "title": "Some DB Paper", "authors": "Tim Kraska, John Doe", "pdf": "", "start_page": 1, "end_page": 10},
		{"issue": 1, "title": "Another Paper", "authors": "Alice Smith", "pdf": "", "start_page": 11, "end_page": 20},
	}
	html := makeHTML(papers)
	srv := newTestServer(html)
	defer srv.Close()

	cfg := vldb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := vldb.NewClient(cfg)
	got, err := c.Search(context.Background(), "kraska", 17, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d results for 'kraska', want 1", len(got))
	}
	if got[0].Authors != "Tim Kraska, John Doe" {
		t.Errorf("got[0].Authors = %q", got[0].Authors)
	}
}

func TestVolumes(t *testing.T) {
	vols := vldb.Volumes()
	if len(vols) < 1 {
		t.Fatal("Volumes() returned empty slice")
	}
	// Newest vol first
	if vols[0].Vol < vols[len(vols)-1].Vol {
		t.Errorf("volumes not sorted newest first: [0].Vol=%d, last.Vol=%d", vols[0].Vol, vols[len(vols)-1].Vol)
	}
	// Year = Vol + 2006
	for _, v := range vols {
		want := v.Vol + 2006
		if v.Year != want {
			t.Errorf("Vol %d: Year = %d, want %d", v.Vol, v.Year, want)
		}
	}
	// Check vol 1 = 2007
	last := vols[len(vols)-1]
	if last.Vol != 1 || last.Year != 2007 {
		t.Errorf("last volume: got Vol=%d Year=%d, want Vol=1 Year=2007", last.Vol, last.Year)
	}
}

func TestAuthorTruncation(t *testing.T) {
	longAuthors := "Aaaaaaaaaa Bbbbbbbbbb, Cccccccccc Dddddddddd, Eeeeeeeeee Ffffffffff, Gggggggggg Hhhhhhhhhh"
	papers := []map[string]any{
		{"issue": 1, "title": "Long Author List Paper", "authors": longAuthors, "pdf": "", "start_page": 1, "end_page": 10},
	}
	html := makeHTML(papers)
	srv := newTestServer(html)
	defer srv.Close()

	cfg := vldb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := vldb.NewClient(cfg)
	got, err := c.List(context.Background(), 17, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d papers, want 1", len(got))
	}
	runes := []rune(got[0].Authors)
	if len(runes) > 80 {
		t.Errorf("Authors length %d > 80 runes", len(runes))
	}
}
