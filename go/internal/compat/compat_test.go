package compat

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestEnvelopes(t *testing.T) {
	for _, tc := range []struct {
		request, status string
		article         any
	}{
		{`{"html":"","options":{},"layer":"readerable"}`, "ok", false},
		{`{"html":"","options":{"url":"https://example.com"},"layer":"api"}`, "empty", nil},
		{`{"html":"","options":{"minScore":null},"layer":"readerable"}`, "error", nil},
		{`{"html":"","layer":"unknown"}`, "error", nil},
		{`{"html":null}`, "error", nil}, {`{} {}`, "error", nil}, {`invalid`, "error", nil},
	} {
		var output bytes.Buffer
		if err := Run(context.Background(), strings.NewReader(tc.request), &output); err != nil {
			t.Fatal(err)
		}
		var result envelope
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Status != tc.status || result.Article != tc.article {
			t.Fatalf("%s: %s", tc.request, output.String())
		}
		if tc.status == "error" && result.Error == "" {
			t.Fatal("missing error")
		}
	}
}

func TestRawEnvelopeOmitsWrapperFields(t *testing.T) {
	const request = `{"html":"<title>A Short Article</title><article><p>Several sentences explain why the compatibility layer has a separate output format. This paragraph has enough text for the engine to identify it as prose.</p></article>","options":{"url":"https://docs.example/","charThreshold":1},"layer":"raw"}`
	var output bytes.Buffer
	if err := Run(t.Context(), strings.NewReader(request), &output); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Status  string
		Article map[string]any
	}
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" || result.Article["title"] != "A Short Article" {
		t.Fatalf("unexpected raw envelope: %s", &output)
	}
	content, ok := result.Article["content"].(string)
	if !ok || !strings.Contains(content, "compatibility layer has a separate output format") {
		t.Fatalf("raw content = %#v", result.Article["content"])
	}
	for _, field := range []string{"engine", "url"} {
		if _, present := result.Article[field]; present {
			t.Errorf("raw result contains wrapper field %q", field)
		}
	}
}
