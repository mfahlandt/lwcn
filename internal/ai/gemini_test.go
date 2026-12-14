package ai

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mfahlandt/lwcn/internal/models"
)

func TestPromptsIncludePublicationDates(t *testing.T) {
	releaseDate := time.Date(2026, 10, 10, 12, 0, 0, 0, time.UTC)
	newsDate := releaseDate.Add(time.Hour)
	releases := []models.Release{{RepoName: "project", TagName: "v1.0.0", PublishedAt: releaseDate}}
	news := []models.NewsItem{{Title: "Project announcement", Source: "Blog", PublishedAt: newsDate}}
	for name, prompt := range map[string]string{
		"newsletter": buildPrompt(releases, news, nil),
		"linkedin":   buildLinkedInPrompt(releases, news),
	} {
		t.Run(name, func(t *testing.T) {
			for _, text := range []string{releaseDate.Format(time.RFC3339), newsDate.Format(time.RFC3339), "Publication dates do not make older events new"} {
				if !strings.Contains(prompt, text) {
					t.Errorf("prompt is missing %q", text)
				}
			}
		})
	}
}

func TestNumbersSectionUsesStableReleaseData(t *testing.T) {
	releases := make([]models.Release, 0, 205)
	for i := 0; i < 171; i++ {
		releases = append(releases, models.Release{
			RepoOwner: "owner",
			RepoName:  fmt.Sprintf("project-%02d", i%37),
			TagName:   "v1.0.0",
		})
	}
	for i := 0; i < 34; i++ {
		releases = append(releases, models.Release{
			RepoOwner: "owner",
			RepoName:  "prerelease-project",
			TagName:   "v1.0.0-rc.1",
		})
	}
	stableReleases := filterStableReleases(releases)
	stats := []models.RepoStats{
		{RepoOwner: "owner", RepoName: "second", Commits: 10, MergedPRs: 2},
		{RepoOwner: "owner", RepoName: "first", Commits: 10, MergedPRs: 4},
	}

	got := replaceNumbersSection(
		"## 📊 Numbers of the Week\n\n- Total stable releases: 72 across 36 projects\n\n## Later Section\nKeep this content.\n",
		stableReleases,
		stats,
	)
	for _, want := range []string{
		"- Total stable releases: 171 across 37 projects",
		"1. owner/first — 10 commits",
		"2. owner/second — 10 commits",
		"1. owner/first — 4 merged PRs",
		"2. owner/second — 2 merged PRs",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("numbers section missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "72 across 36") {
		t.Errorf("numbers section retained model-generated counts:\n%s", got)
	}
	if !strings.Contains(got, "## Later Section\nKeep this content.") {
		t.Errorf("replacing numbers section removed following content:\n%s", got)
	}
}

func TestNumbersSectionIsAddedWhenModelOmitsIt(t *testing.T) {
	got := replaceNumbersSection("Newsletter content.", nil, nil)
	if !strings.Contains(got, "## 📊 Numbers of the Week\n\n- Total stable releases: 0 across 0 projects") {
		t.Errorf("missing deterministic numbers section:\n%s", got)
	}
}

func TestGenerateSummaryCountsStableReleases(t *testing.T) {
	releases := make([]models.Release, 0, 205)
	for i := 0; i < 171; i++ {
		releases = append(releases, models.Release{TagName: "v1.0.0"})
	}
	for i := 0; i < 34; i++ {
		releases = append(releases, models.Release{TagName: "v1.0.0-rc.1"})
	}

	got := generateSummary(&models.Newsletter{Releases: releases})
	if !strings.HasPrefix(got, "This week: 171 stable releases, 0 news items.") {
		t.Errorf("summary = %q, want stable release count", got)
	}
}
