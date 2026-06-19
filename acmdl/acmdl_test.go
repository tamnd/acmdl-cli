package acmdl_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/acmdl-cli/acmdl"
)

func papersPayload(items []map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{
		"message": map[string]any{
			"total-results": len(items),
			"items":         items,
		},
	})
	return b
}

func TestRecent(t *testing.T) {
	payload := papersPayload([]map[string]any{
		{
			"DOI":                    "10.1145/3580305.3599809",
			"title":                  []string{"Scalable Graph Neural Networks for ACM Systems"},
			"author":                 []map[string]any{{"given": "Alice", "family": "Smith"}},
			"published":              map[string]any{"date-parts": [][]int{{2026, 6}}},
			"type":                   "proceedings-article",
			"container-title":        []string{"Proceedings of KDD"},
			"is-referenced-by-count": 5,
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := acmdl.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := acmdl.NewClient(cfg)
	papers, err := c.Recent(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 1 {
		t.Fatalf("got %d papers, want 1", len(papers))
	}
	if papers[0].Title != "Scalable Graph Neural Networks for ACM Systems" {
		t.Errorf("title = %q", papers[0].Title)
	}
	if papers[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", papers[0].Rank)
	}
	if papers[0].Published != "2026-06" {
		t.Errorf("published = %q, want 2026-06", papers[0].Published)
	}
	if papers[0].URL != "https://doi.org/10.1145/3580305.3599809" {
		t.Errorf("url = %q", papers[0].URL)
	}
}

func TestRecentLimit(t *testing.T) {
	items := make([]map[string]any, 5)
	for i := range items {
		items[i] = map[string]any{
			"DOI":                    "10.1145/test",
			"title":                  []string{"Test Paper"},
			"published":              map[string]any{"date-parts": [][]int{{2025}}},
			"is-referenced-by-count": 0,
		}
	}
	payload := papersPayload(items)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := acmdl.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := acmdl.NewClient(cfg)
	papers, err := c.Recent(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 3 {
		t.Fatalf("got %d papers, want 3 (limit applied)", len(papers))
	}
}

func TestSearch(t *testing.T) {
	payload := papersPayload([]map[string]any{
		{
			"DOI":                    "10.1145/3580305.3599810",
			"title":                  []string{"Deep Learning for Systems Optimization"},
			"author":                 []map[string]any{{"given": "Bob", "family": "Jones"}},
			"published":              map[string]any{"date-parts": [][]int{{2024, 3}}},
			"container-title":        []string{"Communications of the ACM"},
			"is-referenced-by-count": 10,
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := acmdl.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := acmdl.NewClient(cfg)
	papers, err := c.Search(context.Background(), "deep learning", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 1 {
		t.Fatalf("got %d papers, want 1", len(papers))
	}
	if papers[0].Authors != "Jones B" {
		t.Errorf("authors = %q, want 'Jones B'", papers[0].Authors)
	}
}
