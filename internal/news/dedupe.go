package news

import (
	"net/url"
	"strings"

	"github.com/mfahlandt/lwcn/internal/models"
)

// canonicalURL strips fragment, utm_* params, trailing slash and case of the host
// so the same article from different sources compares equal.
func canonicalURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return strings.TrimSpace(raw)
	}
	u.Fragment = ""
	u.Host = strings.ToLower(u.Host)
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(strings.ToLower(k), "utm_") {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String()
}

// DedupeByURL keeps the first item per canonical URL. Items without a URL are kept.
func DedupeByURL(items []models.NewsItem) []models.NewsItem {
	seen := make(map[string]bool, len(items))
	out := make([]models.NewsItem, 0, len(items))
	for _, it := range items {
		if it.URL != "" {
			k := canonicalURL(it.URL)
			if seen[k] {
				continue
			}
			seen[k] = true
		}
		out = append(out, it)
	}
	return out
}
