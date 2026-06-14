// Package nasadonki is the library behind the donki command line:
// the HTTP client, request shaping, and typed data models for NASA's DONKI
// (Space Weather Database Of Notifications, Knowledge, Information) API
// (api.nasa.gov/DONKI).
package nasadonki

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Host is the API host this client talks to.
const Host = "api.nasa.gov"

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	APIKey    string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://api.nasa.gov/DONKI",
		APIKey:    "DEMO_KEY",
		UserAgent: "nasadonki-cli/0.1.0 (github.com/tamnd/nasadonki-cli)",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the NASA DONKI API over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Flares fetches solar flare events for a date range.
func (c *Client) Flares(ctx context.Context, start, end string) ([]Flare, error) {
	body, err := c.query(ctx, "/FLR", start, end)
	if err != nil {
		return nil, err
	}
	var raw []rawFlare
	if err := unmarshalList(body, &raw); err != nil {
		return nil, fmt.Errorf("decode flares: %w", err)
	}
	out := make([]Flare, 0, len(raw))
	for _, r := range raw {
		out = append(out, convertFlare(r))
	}
	return out, nil
}

// CMEs fetches coronal mass ejection events for a date range.
func (c *Client) CMEs(ctx context.Context, start, end string) ([]CME, error) {
	body, err := c.query(ctx, "/CME", start, end)
	if err != nil {
		return nil, err
	}
	var raw []rawCME
	if err := unmarshalList(body, &raw); err != nil {
		return nil, fmt.Errorf("decode cmes: %w", err)
	}
	out := make([]CME, 0, len(raw))
	for _, r := range raw {
		out = append(out, convertCME(r))
	}
	return out, nil
}

// SEPs fetches solar energetic particle events for a date range.
func (c *Client) SEPs(ctx context.Context, start, end string) ([]SEP, error) {
	body, err := c.query(ctx, "/SEP", start, end)
	if err != nil {
		return nil, err
	}
	var raw []rawSEP
	if err := unmarshalList(body, &raw); err != nil {
		return nil, fmt.Errorf("decode seps: %w", err)
	}
	out := make([]SEP, 0, len(raw))
	for _, r := range raw {
		out = append(out, convertSEP(r))
	}
	return out, nil
}

// HSSs fetches high speed stream events for a date range.
func (c *Client) HSSs(ctx context.Context, start, end string) ([]HSS, error) {
	body, err := c.query(ctx, "/HSS", start, end)
	if err != nil {
		return nil, err
	}
	var raw []rawHSS
	if err := unmarshalList(body, &raw); err != nil {
		return nil, fmt.Errorf("decode hss: %w", err)
	}
	out := make([]HSS, 0, len(raw))
	for _, r := range raw {
		out = append(out, HSS{ID: r.HSSID, EventTime: r.EventTime})
	}
	return out, nil
}

// Notifications fetches all DONKI notifications for a date range.
func (c *Client) Notifications(ctx context.Context, start, end string) ([]Notification, error) {
	body, err := c.query(ctx, "/notifications", start, end)
	if err != nil {
		return nil, err
	}
	var raw []rawNotification
	if err := unmarshalList(body, &raw); err != nil {
		return nil, fmt.Errorf("decode notifications: %w", err)
	}
	out := make([]Notification, 0, len(raw))
	for _, r := range raw {
		out = append(out, Notification{
			MessageType:      r.MessageType,
			MessageID:        r.MessageID,
			MessageURL:       r.MessageURL,
			MessageBody:      r.MessageBody,
			MessageIssueTime: r.MessageIssueTime,
		})
	}
	return out, nil
}

// query builds a URL for the given endpoint + date range and fetches it.
func (c *Client) query(ctx context.Context, endpoint, start, end string) ([]byte, error) {
	q := url.Values{}
	q.Set("api_key", c.cfg.APIKey)
	if start != "" {
		q.Set("startDate", start)
	}
	if end != "" {
		q.Set("endDate", end)
	}
	return c.get(ctx, c.cfg.BaseURL+endpoint+"?"+q.Encode())
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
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
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}

// unmarshalList handles both null and [] responses as empty slices.
func unmarshalList[T any](body []byte, out *[]T) error {
	if len(body) == 0 || string(body) == "null" {
		*out = nil
		return nil
	}
	return json.Unmarshal(body, out)
}

// --- raw API types ---

type rawLinkedEvent struct {
	ActivityID string `json:"activityID"`
}

type rawInstrument struct {
	DisplayName string `json:"displayName"`
}

type rawFlare struct {
	FlrID          string           `json:"flrID"`
	BeginTime      string           `json:"beginTime"`
	PeakTime       string           `json:"peakTime"`
	EndTime        string           `json:"endTime"`
	ClassType      string           `json:"classType"`
	SourceLocation string           `json:"sourceLocation"`
	LinkedEvents   []rawLinkedEvent `json:"linkedEvents"`
}

type rawCME struct {
	ActivityID     string          `json:"activityID"`
	StartTime      string          `json:"startTime"`
	SourceLocation string          `json:"sourceLocation"`
	Instruments    []rawInstrument `json:"instruments"`
}

type rawSEP struct {
	SepID       string          `json:"sepID"`
	EventTime   string          `json:"eventTime"`
	Instruments []rawInstrument `json:"instruments"`
}

type rawHSS struct {
	HSSID     string `json:"hssID"`
	EventTime string `json:"eventTime"`
}

type rawNotification struct {
	MessageType      string `json:"messageType"`
	MessageID        string `json:"messageID"`
	MessageURL       string `json:"messageURL"`
	MessageBody      string `json:"messageBody"`
	MessageIssueTime string `json:"messageIssueTime"`
}

// --- converters ---

func convertFlare(r rawFlare) Flare {
	linked := make([]string, 0, len(r.LinkedEvents))
	for _, le := range r.LinkedEvents {
		linked = append(linked, le.ActivityID)
	}
	return Flare{
		ID:             r.FlrID,
		BeginTime:      r.BeginTime,
		PeakTime:       r.PeakTime,
		EndTime:        r.EndTime,
		ClassType:      r.ClassType,
		SourceLocation: r.SourceLocation,
		LinkedEvents:   linked,
	}
}

func convertCME(r rawCME) CME {
	instruments := make([]string, 0, len(r.Instruments))
	for _, inst := range r.Instruments {
		instruments = append(instruments, inst.DisplayName)
	}
	return CME{
		ID:             r.ActivityID,
		StartTime:      r.StartTime,
		SourceLocation: r.SourceLocation,
		Instruments:    instruments,
	}
}

func convertSEP(r rawSEP) SEP {
	instruments := make([]string, 0, len(r.Instruments))
	for _, inst := range r.Instruments {
		instruments = append(instruments, inst.DisplayName)
	}
	return SEP{
		ID:          r.SepID,
		EventTime:   r.EventTime,
		Instruments: instruments,
	}
}
