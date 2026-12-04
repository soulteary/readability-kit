package metadata

import (
	"github.com/soulteary/readability-kit/go/internal/html"
	"strings"
	"testing"
)

func TestMetadataPriority(t *testing.T) {
	doc, _ := html.Parse(strings.NewReader(`<title>Original document title</title><meta property="og:title" content="First"><meta property="og:title" content="Last"><meta name="dc.title" content="Dublin wins"><meta name="author" content="Second"><meta name="dc.creator" content="First">`))
	d := Read(doc, false)
	if d.Title != "Dublin wins" || d.Byline == nil || *d.Byline != "First" {
		t.Fatalf("metadata: %+v", d)
	}
}
func TestJSONLD(t *testing.T) {
	input := `<title>Unrelated original title</title><script type="application/ld+json">{"@type":"Article","name":"Missing context"}</script><script type="application/ld+json">{"@context":"https://schema.org","@type":"Article","name":"Short","headline":"Much longer headline","author":[{"name":" A "},{"name":"B"}],"description":"A &amp;amp; B &nbsp;"}</script><script type="application/ld+json">{"@context":"https://schema.org","@type":"Article","name":"Later article"}</script>`
	for engine, want := range map[string]string{"chromium": "Much longer headline", "mozilla": "Short"} {
		doc, _ := html.Parse(strings.NewReader(input))
		d := ReadWithEngine(doc, false, engine)
		if d.Title != want || d.Byline == nil || *d.Byline != "A, B" || d.Excerpt == nil || *d.Excerpt != "A &amp; B &nbsp;" {
			t.Fatalf("%s metadata: %+v", engine, d)
		}
	}
}
func TestTitleHierarchy(t *testing.T) {
	doc, _ := html.Parse(strings.NewReader(`<title>This is a full article title > A site name</title>`))
	if s := articleTitle(doc); s != "This is a full article title" {
		t.Fatal(s)
	}
}

func TestMetadataUsesGraphArticleAndFallsBackWhenDisabled(t *testing.T) {
	input := `<html lang="en" dir="ltr"><head>
		<title>How to build an index: A guide to reading old documents</title>
		<meta name="author" content="Fallback Writer">
		<script type="application/ld+json">not json</script>
		<script type="application/ld+json">{
			"@context":{"@vocab":"https://schema.org/"},
			"@graph":[{"@type":"Organization","name":"Wrong"},
				{"@type":"Article","headline":"A guide to reading old documents","author":{"name":"Graph Writer"},
				"datePublished":"2026-01-01","description":"Index &#x26; title","publisher":{"name":"Example Press"}}]
		}</script>
	</head></html>`
	doc, err := html.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	got := Read(doc, false)
	for _, tc := range []struct {
		name, want string
		got        *string
	}{
		{"title", "A guide to reading old documents", &got.Title},
		{"author", "Graph Writer", got.Byline},
		{"excerpt", "Index & title", got.Excerpt},
		{"publisher", "Example Press", got.SiteName},
		{"published", "2026-01-01", got.PublishedTime},
		{"language", "en", got.Lang},
		{"direction", "ltr", got.Dir},
	} {
		if tc.got == nil || *tc.got != tc.want {
			t.Errorf("%s = %v, want %q", tc.name, tc.got, tc.want)
		}
	}
	fallback := Read(doc, true)
	if fallback.Title != "A guide to reading old documents" || fallback.Byline == nil || *fallback.Byline != "Fallback Writer" ||
		fallback.SiteName != nil || fallback.PublishedTime != nil {
		t.Fatalf("unexpected metadata with JSON-LD disabled: %+v", fallback)
	}
}
