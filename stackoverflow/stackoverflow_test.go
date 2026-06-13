package stackoverflow_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/stackoverflow-cli/stackoverflow"
)

// gzipJSON encodes v as JSON and compresses with gzip.
func gzipJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(raw); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

// serve starts a test server that always returns v as gzip-compressed JSON.
func serve(t *testing.T, v any) *httptest.Server {
	t.Helper()
	body := gzipJSON(t, v)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
}

// clientAt returns a Client pointing to srv.
func clientAt(srv *httptest.Server) *stackoverflow.Client {
	cfg := stackoverflow.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 0
	c := stackoverflow.NewClient(cfg)
	c.SetBaseURL(srv.URL)
	return c
}

// ─── Questions ───────────────────────────────────────────────────────────────

func TestQuestions(t *testing.T) {
	ts := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC).Unix()
	resp := map[string]any{
		"items": []any{
			map[string]any{
				"question_id":   12345,
				"title":         "How do goroutines work?",
				"score":         42,
				"answer_count":  3,
				"is_answered":   true,
				"tags":          []string{"go", "goroutine"},
				"link":          "https://stackoverflow.com/questions/12345",
				"view_count":    1000,
				"creation_date": ts,
				"owner":         map[string]any{"display_name": "gopher"},
			},
			map[string]any{
				"question_id":   67890,
				"title":         "What is a channel?",
				"score":         10,
				"answer_count":  1,
				"is_answered":   false,
				"tags":          []string{"go"},
				"link":          "https://stackoverflow.com/questions/67890",
				"view_count":    500,
				"creation_date": ts,
				"owner":         map[string]any{"display_name": "newbie"},
			},
		},
		"has_more":        false,
		"quota_remaining": 295,
	}

	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	qs, err := c.Questions(context.Background(), "hot", 25)
	if err != nil {
		t.Fatalf("Questions: %v", err)
	}
	if len(qs) != 2 {
		t.Fatalf("want 2 questions, got %d", len(qs))
	}

	q := qs[0]
	if q.QuestionID != 12345 {
		t.Errorf("question_id: want 12345, got %d", q.QuestionID)
	}
	if q.Title != "How do goroutines work?" {
		t.Errorf("title mismatch: got %q", q.Title)
	}
	if q.Score != 42 {
		t.Errorf("score: want 42, got %d", q.Score)
	}
	if !q.IsAnswered {
		t.Error("is_answered: want true, got false")
	}
	if q.OwnerName != "gopher" {
		t.Errorf("owner_name: want %q, got %q", "gopher", q.OwnerName)
	}
	if len(q.Tags) != 2 || q.Tags[0] != "go" {
		t.Errorf("tags: want [go goroutine], got %v", q.Tags)
	}
	wantDate := time.Unix(ts, 0).UTC()
	if !q.CreationDate.Equal(wantDate) {
		t.Errorf("creation_date: want %v, got %v", wantDate, q.CreationDate)
	}
}

func TestQuestionsEmpty(t *testing.T) {
	resp := map[string]any{
		"items":           []any{},
		"has_more":        false,
		"quota_remaining": 290,
	}
	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	qs, err := c.Questions(context.Background(), "hot", 25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(qs) != 0 {
		t.Errorf("want 0 questions, got %d", len(qs))
	}
}

// ─── FeaturedQuestions ───────────────────────────────────────────────────────

func TestFeaturedQuestions(t *testing.T) {
	ts := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC).Unix()
	resp := map[string]any{
		"items": []any{
			map[string]any{
				"question_id":   99999,
				"title":         "Bounty question",
				"score":         5,
				"answer_count":  0,
				"is_answered":   false,
				"tags":          []string{"python"},
				"link":          "https://stackoverflow.com/questions/99999",
				"view_count":    200,
				"creation_date": ts,
				"owner":         map[string]any{"display_name": "bountyseeker"},
			},
		},
		"has_more":        false,
		"quota_remaining": 280,
	}
	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	qs, err := c.FeaturedQuestions(context.Background(), 25)
	if err != nil {
		t.Fatalf("FeaturedQuestions: %v", err)
	}
	if len(qs) != 1 {
		t.Fatalf("want 1 question, got %d", len(qs))
	}
	if qs[0].QuestionID != 99999 {
		t.Errorf("question_id: want 99999, got %d", qs[0].QuestionID)
	}
}

// ─── Search ──────────────────────────────────────────────────────────────────

func TestSearch(t *testing.T) {
	var capturedQuery string
	ts2 := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC).Unix()
	resp := map[string]any{
		"items": []any{
			map[string]any{
				"question_id":   55555,
				"title":         "Search result one",
				"score":         7,
				"answer_count":  2,
				"is_answered":   true,
				"tags":          []string{"go"},
				"link":          "https://stackoverflow.com/questions/55555",
				"view_count":    300,
				"creation_date": ts2,
				"owner":         map[string]any{"display_name": "searcher"},
			},
		},
		"has_more":        false,
		"quota_remaining": 270,
	}

	body := gzipJSON(t, resp)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	cfg := stackoverflow.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 0
	c := stackoverflow.NewClient(cfg)
	c.SetBaseURL(srv.URL)

	qs, err := c.Search(context.Background(), "golang channels", "go", "votes", 10)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(qs) != 1 {
		t.Fatalf("want 1 result, got %d", len(qs))
	}
	if qs[0].Title != "Search result one" {
		t.Errorf("title mismatch: got %q", qs[0].Title)
	}
	if !strings.Contains(capturedQuery, "tagged=go") {
		t.Errorf("want tagged=go in query, got %q", capturedQuery)
	}
	if !strings.Contains(capturedQuery, "sort=votes") {
		t.Errorf("want sort=votes in query, got %q", capturedQuery)
	}
}

// ─── Answers ─────────────────────────────────────────────────────────────────

func TestAnswers(t *testing.T) {
	var capturedQuery string
	ts3 := time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC).Unix()
	resp := map[string]any{
		"items": []any{
			map[string]any{
				"answer_id":     111,
				"question_id":   12345,
				"score":         20,
				"is_accepted":   true,
				"body_markdown": "Use `go func(){}` to start a goroutine.",
				"creation_date": ts3,
				"owner":         map[string]any{"display_name": "expert"},
			},
			map[string]any{
				"answer_id":     222,
				"question_id":   12345,
				"score":         5,
				"is_accepted":   false,
				"body_markdown": "Another approach is...",
				"creation_date": ts3,
				"owner":         map[string]any{"display_name": "helper"},
			},
		},
		"has_more":        false,
		"quota_remaining": 260,
	}

	body := gzipJSON(t, resp)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	cfg := stackoverflow.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 0
	c := stackoverflow.NewClient(cfg)
	c.SetBaseURL(srv.URL)

	answers, err := c.Answers(context.Background(), 12345, 30)
	if err != nil {
		t.Fatalf("Answers: %v", err)
	}
	if len(answers) != 2 {
		t.Fatalf("want 2 answers, got %d", len(answers))
	}
	if answers[0].AnswerID != 111 {
		t.Errorf("answer_id: want 111, got %d", answers[0].AnswerID)
	}
	if !answers[0].IsAccepted {
		t.Error("is_accepted: want true, got false")
	}
	if answers[0].BodyMarkdown == "" {
		t.Error("body_markdown should not be empty")
	}
	if !strings.Contains(capturedQuery, "filter=withbody") {
		t.Errorf("want filter=withbody in query, got %q", capturedQuery)
	}
}

func TestAnswersNotFound(t *testing.T) {
	resp := map[string]any{
		"items":           []any{},
		"has_more":        false,
		"quota_remaining": 250,
	}
	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	_, err := c.Answers(context.Background(), 99999, 30)
	if err == nil {
		t.Fatal("want error on empty answers, got nil")
	}
}

// ─── Tags ────────────────────────────────────────────────────────────────────

func TestTags(t *testing.T) {
	var capturedQuery string
	resp := map[string]any{
		"items": []any{
			map[string]any{"name": "python", "count": 2000000, "has_synonyms": true, "is_moderator_only": false},
			map[string]any{"name": "javascript", "count": 1800000, "has_synonyms": false, "is_moderator_only": false},
			map[string]any{"name": "java", "count": 1500000, "has_synonyms": true, "is_moderator_only": false},
		},
		"has_more":        false,
		"quota_remaining": 240,
	}

	body := gzipJSON(t, resp)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	cfg := stackoverflow.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 0
	c := stackoverflow.NewClient(cfg)
	c.SetBaseURL(srv.URL)

	tags, err := c.Tags(context.Background(), "name", 30)
	if err != nil {
		t.Fatalf("Tags: %v", err)
	}
	if len(tags) != 3 {
		t.Fatalf("want 3 tags, got %d", len(tags))
	}
	if tags[0].Name != "python" {
		t.Errorf("name: want python, got %q", tags[0].Name)
	}
	if tags[0].Count != 2000000 {
		t.Errorf("count: want 2000000, got %d", tags[0].Count)
	}
	if !tags[0].HasSynonyms {
		t.Error("has_synonyms: want true, got false")
	}
	if !strings.Contains(capturedQuery, "sort=name") {
		t.Errorf("want sort=name in query, got %q", capturedQuery)
	}
}

// ─── User ────────────────────────────────────────────────────────────────────

func TestUser(t *testing.T) {
	ts4 := time.Date(2010, 6, 15, 0, 0, 0, 0, time.UTC).Unix()
	resp := map[string]any{
		"items": []any{
			map[string]any{
				"user_id":        1234567,
				"display_name":   "Jon Skeet",
				"reputation":     1500000,
				"location":       "Reading, UK",
				"creation_date":  ts4,
				"link":           "https://stackoverflow.com/users/1234567",
				"answer_count":   40000,
				"question_count": 100,
			},
		},
		"has_more":        false,
		"quota_remaining": 230,
	}
	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	u, err := c.User(context.Background(), 1234567)
	if err != nil {
		t.Fatalf("User: %v", err)
	}
	if u.UserID != 1234567 {
		t.Errorf("user_id: want 1234567, got %d", u.UserID)
	}
	if u.DisplayName != "Jon Skeet" {
		t.Errorf("display_name: want %q, got %q", "Jon Skeet", u.DisplayName)
	}
	if u.Reputation != 1500000 {
		t.Errorf("reputation: want 1500000, got %d", u.Reputation)
	}
	if u.Location != "Reading, UK" {
		t.Errorf("location: want %q, got %q", "Reading, UK", u.Location)
	}
	wantDate := time.Unix(ts4, 0).UTC()
	if !u.CreationDate.Equal(wantDate) {
		t.Errorf("creation_date: want %v, got %v", wantDate, u.CreationDate)
	}
}

func TestUserNotFound(t *testing.T) {
	resp := map[string]any{
		"items":           []any{},
		"has_more":        false,
		"quota_remaining": 220,
	}
	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	_, err := c.User(context.Background(), 0)
	if err == nil {
		t.Fatal("want error for empty user, got nil")
	}
}

// ─── Gzip decompression ──────────────────────────────────────────────────────

func TestGzipDecompression(t *testing.T) {
	resp := map[string]any{
		"items":           []any{},
		"has_more":        false,
		"quota_remaining": 210,
	}
	// serve always sends gzip; verify the client handles it correctly.
	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	tags, err := c.Tags(context.Background(), "popular", 30)
	if err != nil {
		t.Fatalf("gzip decompression failed: %v", err)
	}
	if len(tags) != 0 {
		t.Errorf("want 0 tags, got %d", len(tags))
	}
}

// ─── Quota exceeded ──────────────────────────────────────────────────────────

func TestQuotaExceeded(t *testing.T) {
	resp := map[string]any{
		"error_id":      502,
		"error_message": "Violation of backoff parameter quota",
		"error_name":    "throttle_violation",
	}
	srv := serve(t, resp)
	defer srv.Close()
	c := clientAt(srv)

	_, err := c.Tags(context.Background(), "popular", 10)
	if err == nil {
		t.Fatal("want ErrQuotaExceeded, got nil")
	}
}
