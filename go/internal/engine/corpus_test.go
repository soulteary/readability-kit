// SPDX-License-Identifier: Apache-2.0
package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/soulteary/readability-kit/go/internal/dom"
	"github.com/soulteary/readability-kit/go/internal/html"
)

func TestMozillaCorpusArticleText(t *testing.T) {
	for _, name := range []string{
		"article-author-tag", "base-url", "bug-1255978", "data-url-image",
		"hidden-nodes", "keep-tabular-data", "lazy-image-2", "lazy-image-3",
		"mathjax", "ol", "reordering-paragraphs", "replace-brs", "rtl-1",
		"social-buttons", "table-style-attributes", "videos-2", "visibility-hidden",
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("..", "..", "..", "vendor", "mozilla", "test", "test-pages", name)
			read := func(filename string) []byte {
				t.Helper()
				data, err := os.ReadFile(filepath.Join(dir, filename))
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
			var metadata struct{ Title, Dir string }
			if err := json.Unmarshal(read("expected-metadata.json"), &metadata); err != nil {
				t.Fatal(err)
			}
			input := parseTest(t, string(read("source.html")))
			want := parseTest(t, string(read("expected.html")))
			fields := new(Fields)
			got, err := ExtractOwned(t.Context(), input, Options{
				Engine: "mozilla", CharThreshold: 500, Title: metadata.Title, Fields: fields,
			})
			if err != nil || got == nil {
				t.Fatalf("extraction returned %v, error = %v", got, err)
			}
			withoutSpace := func(r rune) rune {
				if unicode.IsSpace(r) {
					return -1
				}
				return r
			}
			gotText := strings.Map(withoutSpace, dom.Text(got))
			wantText := strings.Map(withoutSpace, dom.Text(want))
			if gotText != wantText {
				match := 0
				for match < min(len(gotText), len(wantText)) && gotText[match] == wantText[match] {
					match++
				}
				t.Errorf("article text differs at byte %d: lengths got %d, want %d; got next %q, want %q",
					match, len(gotText), len(wantText), gotText[match:min(match+60, len(gotText))], wantText[match:min(match+60, len(wantText))])
			}
			if fields.Dir != metadata.Dir {
				t.Errorf("direction = %q, want %q", fields.Dir, metadata.Dir)
			}
		})
	}
}

func TestChromiumLeadImageSelectsHeroAndCredit(t *testing.T) {
	doc := parseTest(t, `<body>
		<figure class="promo"><img src="/promotion.jpg" alt="Off-topic promotion with a long description"></figure>
		<figure class="hero"><img src="/thumbnail.jpg"><img src="/hero.jpg" alt="A cover illustration for the article" srcset="/hero.jpg 1x, /hero2.jpg 2x"></figure>
		<div class="credit"><p>Photo: Example Library</p></div>
		<article><p>The article remains adjacent to its lead image.</p></article>
	</body>`)
	top := dom.Find(doc, "article")
	figure := leadImage(top)
	if figure == nil {
		t.Fatal("lead image was not selected")
	}
	image := dom.Find(figure, "img")
	caption := dom.Find(figure, "figcaption")
	if image == nil || dom.Attr(image, "src") != "/hero.jpg" || caption == nil || dom.Text(caption) != "Photo: Example Library" {
		t.Fatalf("wrong lead image or credit: %s", dom.Inner(figure))
	}
	body := dom.Inner(dom.Find(doc, "body"))
	if strings.Contains(body, "/hero.jpg") || strings.Contains(body, "Example Library") || !strings.Contains(body, "/promotion.jpg") || !strings.Contains(body, "The article remains") {
		t.Fatalf("unexpected lead source cleanup: %s", body)
	}
}

func TestPostProcessPreservesMeaningfulClassesAndUnwrapsContainers(t *testing.T) {
	const markup = `<article><div></div><section id="context"><div class="obsolete">A single <span class="keep other">useful</span> paragraph.</div></section><div id="readability-page-1" class="page extra"><p>Second section.</p></div></article>`
	for _, tc := range []struct {
		name, spanClass, pageClass string
		keepAll                    bool
	}{
		{"selected classes", "keep", "page", false},
		{"all classes", "keep other", "page extra", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := parseTest(t, markup)
			root := dom.Find(doc, "article")
			PostProcess(root, Options{KeepClasses: tc.keepAll, ClassesToPreserve: []string{"keep"}})
			children := elementChildren(root)
			if len(children) != 2 || children[0].Data != "div" || dom.Attr(children[0], "id") != "context" {
				t.Fatalf("unexpected wrapper preservation: %s", dom.Inner(root))
			}
			if got := dom.Attr(dom.Find(root, "span"), "class"); got != tc.spanClass {
				t.Errorf("span class = %q, want %q", got, tc.spanClass)
			}
			if got := dom.Attr(children[1], "class"); got != tc.pageClass {
				t.Errorf("page class = %q, want %q", got, tc.pageClass)
			}
			if got := dom.Text(root); got != "A single useful paragraph.Second section." {
				t.Errorf("postprocessed text = %q", got)
			}
		})
	}
}

func TestNoscriptFallbackRetainsPreviousImageCandidates(t *testing.T) {
	const markup = `<section>
		<div class="placeholder"><img src="small.jpg" srcset="small.jpg 1x"></div>
		<noscript><picture><img src="full.jpg" srcset="small.jpg 1x" alt="Cover photograph"></picture></noscript>
		<img alt="No source">
		<p>Article text.</p>
	</section>`
	doc, err := html.ParseWithOptions(strings.NewReader(markup), html.ParseOptionEnableScripting(false))
	if err != nil {
		t.Fatal(err)
	}
	root := dom.Find(doc, "section")
	unwrapNoscript(doc)
	children := elementChildren(root)
	if len(children) != 3 || children[0].Data != "picture" || children[1].Data != "noscript" || children[2].Data != "p" {
		t.Fatalf("unexpected fallback result: %s", dom.Inner(root))
	}
	image := dom.Find(children[0], "img")
	for _, tc := range []struct{ attr, want string }{
		{"src", "full.jpg"},
		{"data-old-src", "small.jpg"},
		{"srcset", "small.jpg 1x"},
		{"data-old-srcset", ""},
		{"alt", "Cover photograph"},
	} {
		if got := dom.Attr(image, tc.attr); got != tc.want {
			t.Errorf("fallback image %s = %q, want %q", tc.attr, got, tc.want)
		}
	}
}
