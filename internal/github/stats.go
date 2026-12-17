package github

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/go-github/v60/github"
	"github.com/mfahlandt/lwcn/internal/models"
)

// GetRepoStats fetches neutral activity metrics for a repo in [start, end):
// number of commits on the default branch and number of merged pull requests.
// Counts only — no sentiment, no opinion.
func (c *Client) GetRepoStats(ctx context.Context, owner, repo, category string, start, end time.Time) (models.RepoStats, error) {
	// Renamed repos: search does not follow redirects, so query the canonical name.
	owner, repo = c.canonicalName(ctx, owner, repo)
	stats := models.RepoStats{
		RepoOwner:  owner,
		RepoName:   repo,
		Category:   category,
		WindowFrom: start,
		WindowTo:   end,
	}

	// --- Commits on default branch ---
	// GitHub date ranges are inclusive and timestamps have second precision.
	lastSecond := end.Add(-time.Second)
	commitOpts := &github.CommitsListOptions{
		Since:       start,
		Until:       lastSecond,
		ListOptions: github.ListOptions{PerPage: 100},
	}

	commits := 0
	for {
		page, resp, err := c.gh.Repositories.ListCommits(ctx, owner, repo, commitOpts)
		if err != nil {
			// 409 = empty repo, 404 = access issue — keep the stats row but with zeros
			if resp != nil && (resp.StatusCode == 409 || resp.StatusCode == 404) {
				break
			}
			return stats, fmt.Errorf("list commits %s/%s: %w", owner, repo, err)
		}
		commits += len(page)
		if resp == nil || resp.NextPage == 0 {
			break
		}
		commitOpts.Page = resp.NextPage
	}
	stats.Commits = commits

	// --- Merged PRs (via search, returns TotalCount in a single call) ---
	// GitHub search rate limit is 30 req/min authenticated; caller adds delay.
	dateRange := fmt.Sprintf("%s..%s", start.UTC().Format("2006-01-02T15:04:05Z"), lastSecond.UTC().Format("2006-01-02T15:04:05Z"))
	mergedQuery := fmt.Sprintf("repo:%s/%s is:pr is:merged merged:%s", owner, repo, dateRange)
	if total, err := c.searchTotal(ctx, mergedQuery); err == nil {
		stats.MergedPRs = total
	} else {
		// Unknown, not zero: consumers must not rank or print this as 0.
		stats.MergedPRsUnknown = true
		log.Printf("  merged-PR search failed for %s/%s: %v", owner, repo, err)
	}

	return stats, nil
}

// canonicalName resolves the current owner/repo (GitHub redirects renamed
// repos on GET repos/{owner}/{repo}). Cached per client; falls back to the
// input on error.
func (c *Client) canonicalName(ctx context.Context, owner, repo string) (string, string) {
	key := strings.ToLower(owner + "/" + repo)
	c.mu.Lock()
	cached, ok := c.canonical[key]
	c.mu.Unlock()
	if !ok {
		cached = owner + "/" + repo
		if r, _, err := c.gh.Repositories.Get(ctx, owner, repo); err != nil {
			log.Printf("  could not resolve canonical name for %s/%s: %v", owner, repo, err)
		} else if fn := r.GetFullName(); strings.Count(fn, "/") == 1 {
			cached = fn
		}
		c.mu.Lock()
		if c.canonical == nil {
			c.canonical = map[string]string{}
		}
		c.canonical[key] = cached
		c.mu.Unlock()
	}
	o, r, _ := strings.Cut(cached, "/")
	return o, r
}

// searchTotal returns the result count of an issue search. On a rate-limit
// error it waits for the reset once and retries, so a burst doesn't silently
// turn into zero counts in the "Numbers of the Week" ranking.
func (c *Client) searchTotal(ctx context.Context, query string) (int, error) {
	opts := &github.SearchOptions{ListOptions: github.ListOptions{PerPage: 1}}
	for attempt := 0; ; attempt++ {
		res, _, err := c.gh.Search.Issues(ctx, query, opts)
		var rl *github.RateLimitError
		if attempt == 0 && errors.As(err, &rl) {
			wait := time.Until(rl.Rate.Reset.Time) + time.Second
			log.Printf("  search rate limit hit, waiting %s", wait.Round(time.Second))
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return 0, ctx.Err()
			}
			continue
		}
		if err != nil {
			return 0, err
		}
		return res.GetTotal(), nil
	}
}

// FetchAllStats iterates over repos and collects stats for the given window.
// Respects search-API rate limits with a conservative delay (~2.5s per repo,
// 1 search call each ≈ 24 req/min -> stays under 30/min).
func (c *Client) FetchAllStats(ctx context.Context, repos []models.Repository, start, end time.Time) []models.RepoStats {
	log.Printf("Collecting repo stats from %s to %s for %d repos...",
		start.Format("2006-01-02"), end.Format("2006-01-02"), len(repos))

	out := make([]models.RepoStats, 0, len(repos))
	for i, repo := range repos {
		log.Printf("[%d/%d] stats: %s/%s", i+1, len(repos), repo.Owner, repo.Repo)
		s, err := c.GetRepoStats(ctx, repo.Owner, repo.Repo, repo.Category, start, end)
		if err != nil {
			log.Printf("  error: %v", err)
			continue
		}
		if s.Commits > 0 || s.MergedPRs > 0 {
			out = append(out, s)
		}
		// Throttle to stay under the 30 req/min search API limit.
		time.Sleep(2500 * time.Millisecond)
	}
	return out
}
