package news

import (
	"testing"

	"github.com/mfahlandt/lwcn/internal/models"
)

func TestDedupeByURL(t *testing.T) {
	in := []models.NewsItem{
		{Source: "a", URL: "https://Example.com/post/?utm_source=x&id=1#top"},
		{Source: "b", URL: "https://example.com/post?id=1"},
		{Source: "c", URL: "https://example.com/post?id=2"},
		{Source: "d"}, {Source: "e"},
	}
	out := DedupeByURL(in)
	if len(out) != 4 || out[0].Source != "a" || out[1].Source != "c" {
		t.Fatalf("got %+v", out)
	}
}
