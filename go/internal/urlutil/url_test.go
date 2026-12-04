package urlutil

import (
	"github.com/soulteary/readability-kit/go/internal/dom"
	"github.com/soulteary/readability-kit/go/internal/html"
	"net/url"
	"strings"
	"testing"
)

func TestFirstBaseWithHref(t *testing.T) {
	doc, _ := html.Parse(strings.NewReader(`<base target="_blank"><base href="/assets/"><base href="/ignored/">`))
	source, _ := url.Parse("https://example.org/article")
	if got := Base(doc, source).String(); got != "https://example.org/assets/" {
		t.Fatal(got)
	}
}
func TestSrcsetDataURLAndRelativeCandidate(t *testing.T) {
	base, _ := url.Parse("https://example.org/assets/")
	got := fixSrcset(base, "data:image/png;base64,aGVsbG8= 1x, next.png 2x")
	if got != "data:image/png;base64,aGVsbG8= 1x, https://example.org/assets/next.png 2x" {
		t.Fatal(got)
	}
	got = fixSrcset(base, "one.png, two.png 2x")
	if got != "https://example.org/assets/one.png, https://example.org/assets/two.png 2x" {
		t.Fatal(got)
	}
}

func TestWhatwgURLSerialization(t *testing.T) {
	base, _ := url.Parse("https://example.test/section/page")
	for _, tc := range []struct{ in, want string }{
		{"https://www.TeAra.govt.nz/en/place-names/1", "https://www.teara.govt.nz/en/place-names/1"},
		{"https://example.test/path#", "https://example.test/path#"},
		{"https://example.test?x=1", "https://example.test/?x=1"},
		{"https://example.test:443/path", "https://example.test/path"},
		{"\u200b\u200bhttps://about.example.test/path", "https://example.test/section/%E2%80%8B%E2%80%8Bhttps://about.example.test/path"},
	} {
		if got := Resolve(base, tc.in); got != tc.want {
			t.Errorf("%q got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestFixResolvesMediaAndDocumentFragments(t *testing.T) {
	const markup = `<article><a href="#intro">Intro</a><a href="../other">Other</a><picture><source srcset="small.jpg 1x, large.jpg 2x"><img src="cover.jpg"></picture><video poster="poster.jpg" src="video.mp4"></video></article>`
	for _, tc := range []struct{ base, fragment, prefix string }{
		{"https://example.org/docs/page", "#intro", "https://example.org/docs/"},
		{"https://cdn.example.org/assets/", "https://cdn.example.org/assets/#intro", "https://cdn.example.org/assets/"},
	} {
		t.Run(tc.base, func(t *testing.T) {
			doc, err := html.Parse(strings.NewReader(markup))
			if err != nil {
				t.Fatal(err)
			}
			source, err := url.Parse("https://example.org/docs/page")
			if err != nil {
				t.Fatal(err)
			}
			base, err := url.Parse(tc.base)
			if err != nil {
				t.Fatal(err)
			}
			root := dom.Find(doc, "article")
			if tc.fragment == "#intro" {
				Fix(root, base)
			} else {
				FixWithSource(root, base, source)
			}
			for _, check := range []struct{ tag, key, value string }{
				{"a", "href", tc.fragment},
				{"img", "src", tc.prefix + "cover.jpg"},
				{"video", "src", tc.prefix + "video.mp4"},
				{"video", "poster", tc.prefix + "poster.jpg"},
				{"source", "srcset", tc.prefix + "small.jpg 1x, " + tc.prefix + "large.jpg 2x"},
			} {
				if got := dom.Attr(dom.Find(root, check.tag), check.key); got != check.value {
					t.Errorf("%s %s = %q, want %q", check.tag, check.key, got, check.value)
				}
			}
		})
	}
}

func TestResolveNormalizesFileDriveAndPreservesInvalidEncoding(t *testing.T) {
	base, err := url.Parse("file:///C:/articles/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ value, expected string }{
		{"file:///D|/images/a.png", "file:///D:/images/a.png"},
		{"broken%2", "broken%2"},
		{"\t../photos/a.png\r\n", "file:///C:/photos/a.png"},
	} {
		if got := Resolve(base, tc.value); got != tc.expected {
			t.Errorf("Resolve(%q) = %q, want %q", tc.value, got, tc.expected)
		}
	}
}
