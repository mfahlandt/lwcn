package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	gh "github.com/google/go-github/v60/github"
	"github.com/mfahlandt/lwcn/internal/models"
)

func TestStatsExcludeNextMonday(t *testing.T) {
	start, end, err := models.CompletedWeek(time.Date(2026, 10, 12, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	lastSecond := end.Add(-time.Second).UTC().Format(time.RFC3339)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/commits") {
			if r.URL.Query().Get("until") != end.Add(-time.Second).Format(time.RFC3339) {
				t.Errorf("commit end: %s", r.URL.RawQuery)
			}
			w.Write([]byte("[]"))
		} else if r.URL.Path == "/repos/owner/repo" {
			w.Write([]byte(`{"full_name":"owner/repo"}`))
		} else {
			if !strings.Contains(r.URL.Query().Get("q"), ".."+lastSecond) {
				t.Errorf("search end: %s", r.URL.Query().Get("q"))
			}
			w.Write([]byte(`{"total_count":0,"items":[]}`))
		}
	}))
	defer server.Close()
	api := gh.NewClient(server.Client())
	api.BaseURL, err = url.Parse(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	stats, err := (&Client{gh: api}).GetRepoStats(context.Background(), "owner", "repo", "security", start, end)
	if err != nil {
		t.Fatal(err)
	}
	if !stats.WindowFrom.Equal(start) || !stats.WindowTo.Equal(end) {
		t.Fatal("stats metadata does not preserve the common calendar window")
	}
}

func TestSearchTotalWaitsForRateLimitReset(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.Header().Set("X-RateLimit-Limit", "30")
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Unix(), 10))
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"message":"API rate limit exceeded"}`))
			return
		}
		w.Write([]byte(`{"total_count":7,"items":[]}`))
	}))
	defer server.Close()
	api := gh.NewClient(server.Client())
	var err error
	api.BaseURL, err = url.Parse(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	total, err := (&Client{gh: api}).searchTotal(context.Background(), "repo:o/r is:pr")
	if err != nil || total != 7 || calls != 2 {
		t.Fatalf("total=%d calls=%d err=%v", total, calls, err)
	}
}

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	api := gh.NewClient(server.Client())
	var err error
	if api.BaseURL, err = url.Parse(server.URL + "/"); err != nil {
		t.Fatal(err)
	}
	return &Client{gh: api}
}

func TestStatsUseCanonicalNameAndCache(t *testing.T) {
	gets, query := 0, ""
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/repos/old/name":
			gets++
			w.Write([]byte(`{"full_name":"new/renamed"}`))
		case strings.HasSuffix(r.URL.Path, "/commits"):
			w.Write([]byte("[]"))
		default:
			query = r.URL.Query().Get("q")
			w.Write([]byte(`{"total_count":4,"items":[]}`))
		}
	})
	now := time.Now()
	for i := 0; i < 2; i++ {
		s, err := c.GetRepoStats(context.Background(), "old", "name", "x", now.Add(-time.Hour), now)
		if err != nil || s.MergedPRs != 4 || s.MergedPRsUnknown {
			t.Fatalf("stats=%+v err=%v", s, err)
		}
	}
	if !strings.Contains(query, "repo:new/renamed ") || gets != 1 {
		t.Fatalf("query=%q gets=%d", query, gets)
	}
}

func TestStatsSearchFailureIsUnknown(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/commits"):
			w.Write([]byte("[]"))
		case strings.HasPrefix(r.URL.Path, "/search"):
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"message":"boom"}`))
		default:
			w.Write([]byte(`{}`))
		}
	})
	now := time.Now()
	s, err := c.GetRepoStats(context.Background(), "o", "r", "x", now.Add(-time.Hour), now)
	if err != nil || !s.MergedPRsUnknown || s.MergedPRs != 0 {
		t.Fatalf("stats=%+v err=%v", s, err)
	}
}

func TestReleasesSkipPrereleaseAndRollingTags(t *testing.T) {
	now := time.Now()
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		ts := &gh.Timestamp{Time: now}
		json.NewEncoder(w).Encode([]gh.RepositoryRelease{
			{TagName: gh.String("v1.0.0"), PublishedAt: ts},
			{TagName: gh.String("v1.1.0"), Prerelease: gh.Bool(true), PublishedAt: ts},
			{TagName: gh.String("canary"), PublishedAt: ts},
			{TagName: gh.String("Nightly"), PublishedAt: ts},
			{TagName: gh.String("v2"), Draft: gh.Bool(true), PublishedAt: ts},
		})
	})
	got, err := c.GetReleasesInRange(context.Background(), "o", "r", "x", now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil || len(got) != 1 || got[0].TagName != "v1.0.0" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}
