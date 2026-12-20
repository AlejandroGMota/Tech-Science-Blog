package handlers

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The article page reuses frontend/index.html. injectArticleMeta only
// replaces exact strings, so a duplicated or edited tag leaves the generic
// blog values on every article page.
func TestFrontendIndexMetaTagsAreReplacedOnArticlePages(t *testing.T) {
	path := filepath.Join("..", "..", "..", "frontend", "index.html")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("frontend/index.html not available: %v", err)
	}

	out := injectArticleMeta(string(raw), "Título de prueba", "Resumen de prueba", "titulo-de-prueba",
		"", "Alejandro G. Mota", "2026-12-15", "2026-12-16", "Code", "<p>Hola</p>")

	tags := []struct {
		name string
		re   *regexp.Regexp
		want string
	}{
		{"description", regexp.MustCompile(`<meta name="description" content="([^"]*)"`), "Resumen de prueba"},
		{"og:title", regexp.MustCompile(`<meta property="og:title" content="([^"]*)"`), "Título de prueba"},
		{"og:description", regexp.MustCompile(`<meta property="og:description" content="([^"]*)"`), "Resumen de prueba"},
		{"og:url", regexp.MustCompile(`<meta property="og:url" content="([^"]*)"`), domain + "/entradas/titulo-de-prueba"},
		{"og:type", regexp.MustCompile(`<meta property="og:type" content="([^"]*)"`), "article"},
		{"twitter:title", regexp.MustCompile(`<meta name="twitter:title" content="([^"]*)"`), "Título de prueba"},
		{"twitter:description", regexp.MustCompile(`<meta name="twitter:description" content="([^"]*)"`), "Resumen de prueba"},
		{"canonical", regexp.MustCompile(`<link rel="canonical" href="([^"]*)"`), domain + "/entradas/titulo-de-prueba"},
	}
	for _, tag := range tags {
		got := tag.re.FindAllStringSubmatch(out, -1)
		if len(got) != 1 {
			t.Errorf("%s: want exactly 1 tag on an article page, got %d", tag.name, len(got))
			continue
		}
		if got[0][1] != tag.want {
			t.Errorf("%s = %q, want %q", tag.name, got[0][1], tag.want)
		}
	}

	if !strings.Contains(out, "<title>Título de prueba — Alejandro G. Mota</title>") {
		t.Error("article title was not injected into <title>")
	}
	if !strings.Contains(out, `<article class="crawlable-content"><p>Hola</p></article>`) {
		t.Error("article content was not injected into #root")
	}
}
