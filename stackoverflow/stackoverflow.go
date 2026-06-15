// Package stackoverflow is the library behind the so command: the HTTP client,
// request shaping, and the typed data models for the Stack Exchange API v2.3.
//
// The API is public and requires no key. Without a key, the daily quota is
// 300 requests per IP. A key raises the quota to 10,000. Pass it via Config.Key.
//
// All API responses are gzip-compressed regardless of request headers. The
// client decompresses unconditionally using compress/gzip.
package stackoverflow

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const (
	baseURL = "https://api.stackexchange.com/2.3"
)

// DefaultUserAgent identifies the client to the Stack Exchange API.
const DefaultUserAgent = "so/dev (+https://github.com/tamnd/stackoverflow-cli)"

// Sentinel errors returned by the client.
var (
	// ErrNotFound is returned when the API returns no items for the requested id.
	ErrNotFound = errors.New("not found")

	// ErrQuotaExceeded is returned when the API signals quota exhaustion.
	ErrQuotaExceeded = errors.New("API quota exceeded")
)

// Config holds Client constructor parameters.
type Config struct {
	UserAgent string
	// Site is the Stack Exchange site to query (default: stackoverflow).
	Site    string
	Key     string
	Rate    time.Duration
	Retries int
	Timeout time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		UserAgent: DefaultUserAgent,
		Site:      "stackoverflow",
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Stack Exchange API.
type Client struct {
	httpClient *http.Client
	userAgent  string
	site       string
	key        string
	rate       time.Duration
	retries    int
	base       string
	mu         sync.Mutex
	last       time.Time
	backoffEnd time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		userAgent:  cfg.UserAgent,
		site:       cfg.Site,
		key:        cfg.Key,
		rate:       cfg.Rate,
		retries:    cfg.Retries,
		base:       baseURL,
	}
}

// SetBaseURL overrides the API base URL. Primarily used in tests to point the
// client at a local httptest.Server.
func (c *Client) SetBaseURL(u string) {
	c.base = u
}

// envelope is the common response wrapper from the Stack Exchange API.
type envelope[T any] struct {
	Items          []T    `json:"items"`
	HasMore        bool   `json:"has_more"`
	QuotaMax       int    `json:"quota_max"`
	QuotaRemaining int    `json:"quota_remaining"`
	Backoff        int    `json:"backoff"`
	ErrorID        int    `json:"error_id"`
	ErrorMessage   string `json:"error_message"`
	ErrorName      string `json:"error_name"`
}

// buildURL constructs a Stack Exchange API URL from a path and additional params.
// It always adds the site param and optionally the API key.
func (c *Client) buildURL(path string, params url.Values) string {
	if params == nil {
		params = url.Values{}
	}
	params.Set("site", c.site)
	if c.key != "" {
		params.Set("key", c.key)
	}
	base := c.base
	if base == "" {
		base = baseURL
	}
	return base + path + "?" + params.Encode()
}

// get fetches a URL with pacing, backoff enforcement, and retries.
// It always decompresses the gzip response body.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept-Encoding", "gzip")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	// The API returns 400 for logical errors (quota, bad params, etc.).
	// We still want to read the body to check error_id.
	if resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}

	gr, err := gzip.NewReader(resp.Body)
	if err != nil {
		return nil, false, fmt.Errorf("gzip open: %w", err)
	}
	defer func() { _ = gr.Close() }()

	b, err := io.ReadAll(io.LimitReader(gr, 16<<20))
	if err != nil {
		return nil, true, fmt.Errorf("read body: %w", err)
	}
	return b, false, nil
}

// pace blocks until at least c.rate has passed since the last request.
// It also enforces any API-issued backoff period.
func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()

	// Honour any outstanding API backoff.
	if now.Before(c.backoffEnd) {
		time.Sleep(c.backoffEnd.Sub(now))
		now = time.Now()
	}

	// Normal request pacing.
	if c.rate > 0 {
		if wait := c.rate - now.Sub(c.last); wait > 0 {
			time.Sleep(wait)
		}
	}
	c.last = time.Now()
}

// setBackoff records an API-issued backoff deadline.
func (c *Client) setBackoff(seconds int) {
	if seconds <= 0 {
		return
	}
	c.mu.Lock()
	end := time.Now().Add(time.Duration(seconds) * time.Second)
	if end.After(c.backoffEnd) {
		c.backoffEnd = end
	}
	c.mu.Unlock()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// decodeEnvelope fetches rawURL, decompresses, and decodes the response.
// It enforces backoff and surfaces quota errors.
func decodeEnvelope[T any](ctx context.Context, c *Client, rawURL string) (envelope[T], error) {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return envelope[T]{}, err
	}

	var env envelope[T]
	if err := json.Unmarshal(body, &env); err != nil {
		return envelope[T]{}, fmt.Errorf("decode response: %w", err)
	}

	// Enforce any API-issued backoff for the next request.
	c.setBackoff(env.Backoff)

	// Detect quota exhaustion or other API errors.
	if env.ErrorID != 0 {
		if env.ErrorID == 502 {
			return env, ErrQuotaExceeded
		}
		return env, fmt.Errorf("API error %d: %s", env.ErrorID, env.ErrorMessage)
	}

	return env, nil
}

// Questions fetches questions with the given sort (hot|creation|votes|activity).
func (c *Client) Questions(ctx context.Context, sort string, limit int) ([]Question, error) {
	if limit <= 0 {
		limit = 25
	}
	params := url.Values{
		"sort":     []string{sort},
		"order":    []string{"desc"},
		"pagesize": []string{strconv.Itoa(limit)},
	}
	rawURL := c.buildURL("/questions", params)

	env, err := decodeEnvelope[wireQuestion](ctx, c, rawURL)
	if err != nil {
		return nil, err
	}

	out := make([]Question, 0, len(env.Items))
	for _, w := range env.Items {
		out = append(out, toQuestion(w))
	}
	return out, nil
}

// UnansweredQuestions fetches questions that have no accepted answer.
func (c *Client) UnansweredQuestions(ctx context.Context, limit int) ([]Question, error) {
	if limit <= 0 {
		limit = 25
	}
	params := url.Values{
		"sort":     []string{"votes"},
		"order":    []string{"desc"},
		"pagesize": []string{strconv.Itoa(limit)},
		"answers":  []string{"0"},
	}
	rawURL := c.buildURL("/questions", params)

	env, err := decodeEnvelope[wireQuestion](ctx, c, rawURL)
	if err != nil {
		return nil, err
	}

	out := make([]Question, 0, len(env.Items))
	for _, w := range env.Items {
		out = append(out, toQuestion(w))
	}
	return out, nil
}

// FeaturedQuestions fetches questions with active bounties (the "featured" tab).
func (c *Client) FeaturedQuestions(ctx context.Context, limit int) ([]Question, error) {
	if limit <= 0 {
		limit = 25
	}
	params := url.Values{
		"pagesize": []string{strconv.Itoa(limit)},
		"order":    []string{"desc"},
		"sort":     []string{"activity"},
	}
	rawURL := c.buildURL("/questions/featured", params)

	env, err := decodeEnvelope[wireQuestion](ctx, c, rawURL)
	if err != nil {
		return nil, err
	}

	out := make([]Question, 0, len(env.Items))
	for _, w := range env.Items {
		out = append(out, toQuestion(w))
	}
	return out, nil
}

// Search searches questions via /search/advanced.
func (c *Client) Search(ctx context.Context, q, tagged, sort string, limit int) ([]Question, error) {
	if limit <= 0 {
		limit = 25
	}
	if sort == "" {
		sort = "relevance"
	}
	params := url.Values{
		"q":        []string{q},
		"sort":     []string{sort},
		"pagesize": []string{strconv.Itoa(limit)},
		"order":    []string{"desc"},
	}
	if tagged != "" {
		params.Set("tagged", tagged)
	}
	rawURL := c.buildURL("/search/advanced", params)

	env, err := decodeEnvelope[wireQuestion](ctx, c, rawURL)
	if err != nil {
		return nil, err
	}

	out := make([]Question, 0, len(env.Items))
	for _, w := range env.Items {
		out = append(out, toQuestion(w))
	}
	return out, nil
}

// Answers fetches answers for a question, sorted by votes, with body markdown.
func (c *Client) Answers(ctx context.Context, questionID, limit int) ([]Answer, error) {
	if limit <= 0 {
		limit = 30
	}
	params := url.Values{
		"sort":     []string{"votes"},
		"order":    []string{"desc"},
		"pagesize": []string{strconv.Itoa(limit)},
		"filter":   []string{"withbody"},
	}
	path := fmt.Sprintf("/questions/%d/answers", questionID)
	rawURL := c.buildURL(path, params)

	env, err := decodeEnvelope[wireAnswer](ctx, c, rawURL)
	if err != nil {
		return nil, err
	}
	if len(env.Items) == 0 {
		return nil, ErrNotFound
	}

	out := make([]Answer, 0, len(env.Items))
	for _, w := range env.Items {
		out = append(out, toAnswer(w))
	}
	return out, nil
}

// Tags fetches popular tags.
func (c *Client) Tags(ctx context.Context, sort string, limit int) ([]Tag, error) {
	if limit <= 0 {
		limit = 30
	}
	if sort == "" {
		sort = "popular"
	}
	params := url.Values{
		"sort":     []string{sort},
		"order":    []string{"desc"},
		"pagesize": []string{strconv.Itoa(limit)},
	}
	rawURL := c.buildURL("/tags", params)

	env, err := decodeEnvelope[wireTag](ctx, c, rawURL)
	if err != nil {
		return nil, err
	}

	out := make([]Tag, 0, len(env.Items))
	for _, w := range env.Items {
		out = append(out, toTag(w))
	}
	return out, nil
}

// GetQuestion fetches a single question by its numeric id.
func (c *Client) GetQuestion(ctx context.Context, questionID int) (Question, error) {
	path := fmt.Sprintf("/questions/%d", questionID)
	rawURL := c.buildURL(path, nil)

	env, err := decodeEnvelope[wireQuestion](ctx, c, rawURL)
	if err != nil {
		return Question{}, err
	}
	if len(env.Items) == 0 {
		return Question{}, ErrNotFound
	}
	return toQuestion(env.Items[0]), nil
}

// User fetches a user profile by numeric id.
func (c *Client) User(ctx context.Context, userID int) (User, error) {
	path := fmt.Sprintf("/users/%d", userID)
	rawURL := c.buildURL(path, nil)

	env, err := decodeEnvelope[wireUser](ctx, c, rawURL)
	if err != nil {
		return User{}, err
	}
	if len(env.Items) == 0 {
		return User{}, ErrNotFound
	}
	return toUser(env.Items[0]), nil
}
