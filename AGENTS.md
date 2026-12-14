# AGENTS.md - AI Assistant Guidelines

This file provides context and guidelines for AI assistants working with this codebase.

## Project Overview

**LWCN (Last Week in Cloud Native)** is an automated newsletter generation system that:
1. Crawls news from multiple sources
2. Fetches GitHub releases from 100+ CNCF ecosystem repositories
3. Processes content using Google Gemini AI to generate newsletter summaries and LinkedIn posts
4. Publishes content via a Hugo static website at [https://lwcn.dev](https://lwcn.dev)

## Tech Stack

- **Language**: Go 1.21+
- **Website**: Hugo with PaperMod theme
- **AI**: Google Gemini API
- **CI/CD**: GitHub Actions
- **Hosting**: GitHub Pages

## Project Structure

``` 
lwcn/
├── cmd/
│   ├── release-crawler/    # News crawler CLI (RSS, Heise, HackerNews)
│   │   └── main.go
│   ├── github-releases/    # GitHub releases crawler CLI
│   │   └── main.go
│   ├── ai-processor/       # AI newsletter generator CLI
│   │   └── main.go
│   ├── backfill-newsletter/ # Tool to generate historical newsletters
│   │   └── main.go
│   ├── sync-cncf-projects/ # Syncs CNCF projects from Landscape YAML
│   │   └── main.go
│   └── debug-heise/        # Debug tool for Heise scraping
│       └── main.go
├── internal/
│   ├── ai/                 # Gemini AI integration (draft.go, gemini.go)
│   ├── cncf/               # CNCF Landscape YAML client
│   ├── config/             # Configuration loader
│   ├── github/             # GitHub API client
│   ├── models/             # Data models (news, releases, newsletter)
│   └── news/               # News fetchers (rss.go, scraper.go, hackernews.go)
├── config/
│   ├── repositories.yaml   # Auto-generated from CNCF Landscape + additional repos
│   ├── additional-repos.yaml # Manually curated non-CNCF repos to track
│   └── news-sources.yaml   # RSS feeds, scrape sources, HackerNews keywords
├── data/                   # Generated JSON data (gitignored)
├── website/
│   ├── hugo.toml           # Hugo configuration
│   ├── content/
│   │   ├── newsletter/     # Generated newsletter posts
│   │   ├── impressum.md    # Legal imprint (German law)
│   │   └── datenschutz.md  # Privacy policy (GDPR)
│   ├── layouts/
│   │   ├── _default/       # Base templates (baseof.html, single.html)
│   │   ├── newsletter/     # Newsletter templates (list.html, single.html, rss.xml)
│   │   └── partials/
│   │       ├── header.html
│   │       ├── footer.html
│   │       ├── newsletter-card.html
│   │       ├── cookie-consent.html
│   │       └── cookie-consent-js.html
│   └── static/
│       ├── css/style.css
│       └── js/cookie-consent.js
├── .github/
│   └── workflows/
│       ├── deploy.yml      # Hugo site deployment
│       ├── newsletter.yml  # Weekly newsletter generation
│       └── test.yml        # Go tests and linting
├── Makefile
├── README.md
└── AGENTS.md               # This file
```

## Coding Conventions

### Go Code

- Follow standard Go conventions and `gofmt`
- Use meaningful package names
- Error handling: always handle errors, don't ignore them
- Use structured logging where appropriate
- Keep functions small and focused

```go
// Example error handling pattern
result, err := doSomething()
if err != nil {
    return fmt.Errorf("failed to do something: %w", err)
}
```

### Hugo/HTML

- Use Hugo partials for reusable components
- Keep JavaScript in separate `.js` files (not inline in templates)
- CSS can be inline in partials for component-specific styles
- Use Hugo's built-in functions where possible

### Configuration

- Environment variables for secrets (GITHUB_TOKEN, GEMINI_API_KEY)
- YAML files for static configuration (repositories.yaml)
- TOML for Hugo configuration (hugo.toml)

## Important Files

| File | Purpose |
|------|---------|
| `cmd/release-crawler/main.go` | Entry point for news crawler (RSS, Heise, HackerNews) |
| `cmd/github-releases/main.go` | Entry point for GitHub releases crawler |
| `cmd/ai-processor/main.go` | Entry point for AI newsletter generator |
| `cmd/sync-cncf-projects/main.go` | Entry point for CNCF project sync |
| `internal/ai/gemini.go` | Gemini API client |
| `internal/ai/draft.go` | Newsletter draft generation logic |
| `internal/cncf/landscape.go` | CNCF Landscape YAML client with release-repo overrides |
| `internal/news/rss.go` | RSS feed parser |
| `internal/news/scraper.go` | Heise web scraper |
| `internal/news/hackernews.go` | Hacker News API client |
| `config/repositories.yaml` | Auto-generated list of GitHub repos to monitor |
| `config/additional-repos.yaml` | Manually curated non-CNCF repos |
| `config/news-sources.yaml` | RSS feeds, scrape sources, HackerNews config |
| `website/hugo.toml` | Hugo site configuration |
| `website/layouts/_default/baseof.html` | Base HTML template |
| `website/layouts/newsletter/single.html` | Newsletter page template |
| `.github/workflows/*.yml` | CI/CD pipelines |

## Common Tasks

### Adding a New Repository to Track

CNCF projects are auto-synced from the official `cncf/landscape` YAML using
`repo_url` and `project` (graduated, incubating, sandbox). Release-repo overrides
in `internal/cncf/landscape.go` preserve OpenTelemetry Collector and Confidential
Containers Operator coverage. To add a **non-CNCF** repository,
edit `config/additional-repos.yaml`:
```yaml
additional_repositories:
  - owner: new-owner
    repo: new-repo
    name: My Project
    category: my-category
```

Then run `make sync-repos` to regenerate `config/repositories.yaml`.

> **Note:** Do NOT edit `config/repositories.yaml` manually — it is auto-generated.

### Syncing CNCF Projects

```bash
make sync-repos          # Fetch CNCF projects + merge additional repos → repositories.yaml
make sync-repos-dry      # Preview without writing
```

### Adding a New RSS Feed

Edit `config/news-sources.yaml`:
```yaml
rss_feeds:
  - name: "CNCF Blog"
    url: "https://www.cncf.io/feed/"
  - name: "New Feed"     # Add new entry
    url: "https://example.com/feed/"
```

### Adding Hacker News Keywords

Edit `config/news-sources.yaml`:
```yaml
hackernews:
  enabled: true
  keywords:
    - "kubernetes"
    - "new-keyword"      # Add new keyword
```

### Creating a New Hugo Partial

1. Create file in `website/layouts/partials/`
2. Include in template with `{{ partial "filename.html" . }}`

### Adding New CLI Flags

Use Go's `flag` package:
```go
var configPath = flag.String("config", "config/repositories.yaml", "Path to config file")
flag.Parse()
```

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `GITHUB_TOKEN` | Yes | GitHub PAT for API access |
| `GEMINI_API_KEY` | Yes | Google AI Studio API key |

## Build & Run Commands

```bash
# Build all binaries
make build

# CNCF Sync
make sync-repos          # Sync CNCF projects from Landscape YAML + additional repos
make sync-repos-dry      # Dry-run sync (preview without writing)

# Crawling
make crawl-news          # Fetch news from RSS, Heise, HackerNews
make crawl-releases      # Fetch GitHub releases from CNCF repos
make crawl-all           # Fetch all sources

# Newsletter Generation
make generate-newsletter # Generate newsletter draft with AI
make generate-linkedin   # Generate only LinkedIn post
make newsletter          # Full workflow (sync + crawl + generate)

# Backfill Historical Newsletters
make backfill            # Generate newsletters for past 3 weeks
make backfill WEEKS=5    # Generate newsletters for past 5 weeks

# Hugo
make hugo-serve          # Start Hugo dev server
make hugo-build          # Build Hugo site for production

# Code Quality
make fmt                 # Format Go code
make lint                # Run linter
make test                # Run tests
make deps                # Download dependencies
```

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...
```

## Legal Compliance (GDPR)

This project includes GDPR-compliant features:
- Cookie consent banner (must be accepted before Google Analytics loads)
- Privacy policy page (`/datenschutz/`)
- Imprint page (`/impressum/`) — references **§ 5 DDG**, **§ 18 Abs. 2 MStV**, **§§ 7-10 DDG** and the **EU Digital Services Act (DSA)**. The old TMG / RStV references are no longer current and must not be reintroduced.
- IP anonymization enabled for Google Analytics

## Editorial & AI Policy

All Gemini prompts in `internal/ai/gemini.go` include a shared
`neutralityPolicy` constant that forbids:

- Marketing / hype words ("revolutionary", "game-changing", "seamless", …)
- Vendor pitches and promotional phrasing from release notes
- Opinions / sentiment / hot takes from blog posts or Hacker News
- Sponsored or partner content (rule #10 of the newsletter prompt) —
  sponsors are **never** inserted by the AI; they are added manually
  post-generation via the `{{< sponsored >}}` shortcode.
- Vendor / commercial news (rule #8): LWCN covers **open source only** — no
  managed cloud services (AWS, Azure, Google Cloud, …), no closed-source
  products, no analyst rankings. Enforced at crawl time by
  `internal/news/filter.go`, configured in `config/news-sources.yaml`:
  - Feeds marked `vendor: true` only pass items with an open-source signal
    ("open source" in any spelling, `oss_keywords`, or a tracked project
    name from `config/repositories.yaml` in the title, minus
    `project_name_ignore`). These items are labeled `VENDOR BLOG` in the
    prompt and may only be used for facts about the OSS project.
  - Other sources: titles hitting `exclude_keywords` are dropped unless the
    item carries an open-source signal.
  - Broad editorial feeds such as TechTarget use `require_oss: true` to keep
    only items with an open-source signal, without labeling them as vendor blogs.
- Stale topics (rule #9): only report the last 7 days. `internal/ai/history.go`
  feeds the previous 3 editions into the prompt ("PREVIOUSLY COVERED") and
  drops follow-up articles about an already-covered Kubernetes minor release
  (e.g. the "Kubernetes v1.37: <feature>" blog series) before the AI sees them.
  The articles page still lists everything crawled.

Weekly publication dates are enforced in code via `internal/models/period.go`:
only valid timestamps in the previous completed UTC calendar week
(Monday 00:00 inclusive to Monday 00:00 exclusive) are accepted, with a second
filter in `ai-processor` before editorial generation, article listings, and
LinkedIn output. Never substitute crawl or update dates for publication dates.
Stats windows must fit entirely within the publication period. Historical
backfills filter against the selected historical week instead.

The "Numbers of the Week" section is fed **exact, pre-computed numbers**
from `internal/github/stats.go`. The AI must render them verbatim and
never invent stats.

## Sponsored & Partner Content

LWCN may carry clearly labeled paid placements. The full workflow is
documented in [`docs/SPONSORED_CONTENT.md`](docs/SPONSORED_CONTENT.md).

- Shortcode: `website/layouts/shortcodes/sponsored.html`
- Styling: `.sponsored` block in `website/static/css/style.css`
- Public policy: `/about/#independence--sponsorship`
- Legal disclosure: `/impressum/#advertising--sponsored-content`

Never mix sponsored content into the AI-generated editorial sections.
Always use the shortcode. Outbound sponsor links get
`rel="sponsored nofollow noopener"` automatically.

## Social Publishing

After a newsletter PR is merged to `main`:

1. `deploy.yml` (name: **Deploy Hugo Site**) builds & publishes the site.
2. `social-publish.yml` triggers via `workflow_run` and posts a short
   teaser to Bluesky + X (Twitter) if the respective credentials are
   present in GitHub secrets.
3. The teasers are generated **in a single combined Gemini call**
   (`GenerateSocialShorts`) that returns a JSON object with
   `linkedin_short`, `tweet`, `bluesky` — saving 2 API calls per
   edition vs. generating them separately.

Files written by `ai-processor`:
- `YYYY-week-XX-linkedin.txt`       — long LinkedIn article
- `YYYY-week-XX-linkedin-short.txt` — LinkedIn teaser
- `YYYY-week-XX-tweet.txt`          — X / Twitter teaser (≤280 chars incl. URL)
- `YYYY-week-XX-bluesky.txt`        — Bluesky teaser (≤300 chars incl. URL)

Secrets used by the publisher (all optional — platform is skipped if any
is missing):
- `BLUESKY_HANDLE`, `BLUESKY_APP_PASSWORD`
- `X_API_KEY`, `X_API_SECRET`, `X_ACCESS_TOKEN`, `X_ACCESS_SECRET`

## API Rate Limits

- **GitHub API**: 5000 requests/hour with token, 60/hour without
- **GitHub Search API** (used for `stats-*.json`): 30 req/min authenticated — `FetchAllStats` makes one search call per repo, throttles to 2.5s/repo and waits for the reset once on a rate-limit error.
- **Gemini API**: Check current limits at Google AI Studio. Weekly run costs 3 calls (newsletter + long LinkedIn + combined shorts).

## Notes for AI Assistants

1. **Hugo Templates**: Avoid complex Go template logic inside `<script>` tags - it causes parsing errors. Use separate `.js` files instead.

2. **German Legal Requirements**: This project targets German users, so Impressum and Datenschutz pages are legally required. Use **DDG** and **MStV** citations, not the repealed TMG / RStV.

3. **Privacy First**: Always load analytics only after user consent. The cookie consent system uses both localStorage and cookies.

4. **File Paths**: Use forward slashes in code, even on Windows.

5. **Generated Content**: Files in `data/` and `website/content/newsletter/` are auto-generated — don't manually edit them. EXCEPTION: a human editor may append a `{{< sponsored >}}` block at the end of a weekly file (before the "View all articles" link). Do not touch the AI-generated editorial sections above it.

6. **Neutrality over engagement**: When extending prompts, keep the `neutralityPolicy` intact and never add hype adjectives or "engagement-optimizing" phrasing.

6. **Four CLIs**: The project has four separate CLI tools:
   - `release-crawler`: Fetches news (RSS, Heise, HackerNews) → outputs to `data/news-YYYY-MM-DD.json`
   - `github-releases`: Fetches GitHub releases → outputs to `data/releases-YYYY-MM-DD.json`
   - `ai-processor`: Generates newsletter from data files → outputs to `website/content/newsletter/`
   - `sync-cncf-projects`: Syncs CNCF projects from Landscape YAML → outputs to `config/repositories.yaml`

7. **LinkedIn Posts**: The AI processor generates two LinkedIn posts:
   - `YYYY-week-XX-linkedin.txt`: Longer newsletter article for LinkedIn Newsletter (includes link to website)
   - `YYYY-week-XX-linkedin-short.txt`: Short teaser post to promote the LinkedIn newsletter
   Use the `-linkedin` flag to generate only LinkedIn posts without the full newsletter.

8. **Weekly Workflow**: The newsletter workflow has several Monday UTC cron slots (GitHub delays scheduled runs by hours). The first slot that fires creates the PR; a `check` job skips later scheduled slots once this week's file or `newsletter/week-XX-YYYY-*` branch exists. Manual runs are never skipped.
