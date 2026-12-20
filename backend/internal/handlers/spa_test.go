package handlers

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestExtractSlug(t *testing.T) {
	cases := map[string]string{
		"/entradas/mi-articulo":      "mi-articulo",
		"/entradas/mi-articulo/":     "mi-articulo",
		"/entradas/mi-articulo.html": "mi-articulo",
		"/entradas/":                 "",
		"/entradas":                  "",
		"/entradas/a/b":              "",
		"/":                          "",
		"/admin/entradas/x":          "",
	}
	for path, want := range cases {
		if got := extractSlug(path); got != want {
			t.Errorf("extractSlug(%q) = %q, want %q", path, got, want)
		}
	}
}

const miniIndex = `<html><head>
<title>Alejandro G. Mota — Blog</title>
<meta name="description" content="Blog personal de Alejandro G. Mota. Code, Business, Ideas y todo lo que vale la pena documentar." />
<meta property="og:title" content="Alejandro G. Mota — Blog" />
</head><body><div id="root"></div></body></html>`

func TestInjectArticleMetaEscapesTitleAndExcerpt(t *testing.T) {
	out := injectArticleMeta(miniIndex, `Go "rápido" & <seguro>`, `Uno > dos`, "go-rapido",
		"", "Alejandro G. Mota", "2026-12-15", "2026-12-16", "", "<p>x</p>")

	if !strings.Contains(out, `<title>Go &#34;rápido&#34; &amp; &lt;seguro&gt; — Alejandro G. Mota</title>`) {
		t.Errorf("title not escaped:\n%s", out)
	}
	if !strings.Contains(out, `<meta name="description" content="Uno &gt; dos" />`) {
		t.Errorf("description not escaped:\n%s", out)
	}
	if strings.Contains(out, "<seguro>") {
		t.Error("raw < > from the title reached the HTML")
	}
}

func TestInjectArticleMetaJSONLD(t *testing.T) {
	out := injectArticleMeta(miniIndex, "Título </script>", "Resumen", "titulo",
		"https://img.example/cover.png", "Alejandro G. Mota", "2026-12-15", "2026-12-16", "Code", "<p>x</p>")

	re := regexp.MustCompile(`<script type="application/ld\+json">(.*?)</script>`)
	m := re.FindStringSubmatch(out)
	if m == nil {
		t.Fatal("no JSON-LD script found")
	}
	if strings.Count(out, "</script>") != 1 {
		t.Fatal("the title's </script> closed the JSON-LD block early")
	}
	var ld map[string]any
	if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
		t.Fatalf("JSON-LD is not valid JSON: %v", err)
	}
	checks := map[string]any{
		"@type":          "BlogPosting",
		"headline":       "Título </script>",
		"url":            domain + "/entradas/titulo",
		"datePublished":  "2026-12-15",
		"dateModified":   "2026-12-16",
		"image":          "https://img.example/cover.png",
		"articleSection": "Code",
	}
	for k, want := range checks {
		if ld[k] != want {
			t.Errorf("JSON-LD %s = %v, want %v", k, ld[k], want)
		}
	}
}

func TestInjectArticleMetaFallbackImageAndNoCategory(t *testing.T) {
	out := injectArticleMeta(miniIndex, "T", "E", "t", "", "A", "2026-01-01", "2026-01-01", "", "")
	if !strings.Contains(out, `<meta property="og:image" content="`+domain+`/favicon-64.png" />`) {
		t.Error("missing fallback og:image")
	}
	if strings.Contains(out, "articleSection") {
		t.Error("articleSection should be omitted when the category is empty")
	}
}
