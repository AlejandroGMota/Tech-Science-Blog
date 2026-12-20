package handlers

import (
	"encoding/xml"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlejandroGMota/Tech-Science-Blog/backend/internal/models"
	"github.com/AlejandroGMota/Tech-Science-Blog/backend/internal/store"
)

func TestRobotsTXT(t *testing.T) {
	rec := httptest.NewRecorder()
	NewSEOHandler(store.NewMemoryStore()).RobotsTXT(rec, httptest.NewRequest("GET", "/robots.txt", nil))

	body := rec.Body.String()
	for _, want := range []string{"Disallow: /admin/", "Sitemap: " + domain + "/sitemap.xml"} {
		if !strings.Contains(body, want) {
			t.Errorf("robots.txt missing %q", want)
		}
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestSitemapXMLListsEveryArticle(t *testing.T) {
	s := store.NewMemoryStore()
	upd := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	for _, slug := range []string{"uno", "dos"} {
		a := &models.Article{Slug: slug, Title: slug, PublishedAt: upd}
		if err := s.CreateArticle(a); err != nil {
			t.Fatal(err)
		}
	}

	rec := httptest.NewRecorder()
	NewSEOHandler(s).SitemapXML(rec, httptest.NewRequest("GET", "/sitemap.xml", nil))

	var got struct {
		URLs []struct {
			Loc     string `xml:"loc"`
			LastMod string `xml:"lastmod"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("sitemap is not valid XML: %v", err)
	}
	locs := map[string]string{}
	for _, u := range got.URLs {
		locs[u.Loc] = u.LastMod
	}
	for _, want := range []string{domain + "/", domain + "/entradas", domain + "/entradas/uno", domain + "/entradas/dos"} {
		if _, ok := locs[want]; !ok {
			t.Errorf("sitemap missing %s", want)
		}
	}
	if len(got.URLs) != 4 {
		t.Errorf("want 4 URLs, got %d", len(got.URLs))
	}
	if lm := locs[domain+"/entradas/uno"]; len(lm) != len("2006-01-02") {
		t.Errorf("article lastmod = %q, want a YYYY-MM-DD date", lm)
	}
}
