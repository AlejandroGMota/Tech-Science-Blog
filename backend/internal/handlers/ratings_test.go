package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AlejandroGMota/Tech-Science-Blog/backend/internal/models"
	"github.com/AlejandroGMota/Tech-Science-Blog/backend/internal/store"
)

func rate(t *testing.T, h *RatingHandler, slug, body, ip string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/articles/{slug}/rating", h.Rate)
	req := httptest.NewRequest(http.MethodPost, "/api/articles/"+slug+"/rating", strings.NewReader(body))
	req.Header.Set("X-Real-IP", ip)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestRateMissingArticleIsNotFoundAndNotSaved(t *testing.T) {
	s, err := store.NewSQLiteStore(filepath.Join(t.TempDir(), "blog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateArticle(&models.Article{Slug: "go-channels", Title: "Go channels"}); err != nil {
		t.Fatal(err)
	}
	h := NewRatingHandler(s)

	if rec := rate(t, h, "no-existe", `{"score":5}`, "1.1.1.1"); rec.Code != http.StatusNotFound {
		t.Fatalf("missing article: got %d, want 404", rec.Code)
	}
	if sum, _ := s.GetArticleRating("no-existe"); sum.Count != 0 {
		t.Fatalf("missing article kept %d ratings", sum.Count)
	}

	if rec := rate(t, h, "go-channels", `{"score":4}`, "1.1.1.1"); rec.Code != http.StatusCreated {
		t.Fatalf("first rating: got %d, want 201", rec.Code)
	}
	if rec := rate(t, h, "go-channels", `{"score":2}`, "1.1.1.1"); rec.Code != http.StatusConflict {
		t.Fatalf("second rating from same IP: got %d, want 409", rec.Code)
	}
}
