package nasadonki_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/nasadonki-cli/nasadonki"
)

const flaresJSON = `[
  {
    "flrID": "2024-01-01T12:00:00-FLR-001",
    "beginTime": "2024-01-01T12:00Z",
    "peakTime": "2024-01-01T12:05Z",
    "endTime": "2024-01-01T12:15Z",
    "classType": "M2.3",
    "sourceLocation": "S10W10",
    "linkedEvents": [
      {"activityID": "2024-01-01T14:00:00-CME-001"}
    ]
  }
]`

const cmesJSON = `[
  {
    "activityID": "2024-01-01T14:00:00-CME-001",
    "startTime": "2024-01-01T14:00Z",
    "sourceLocation": "N10E20",
    "instruments": [
      {"displayName": "SOHO: LASCO/C2"}
    ]
  }
]`

const sepsJSON = `[
  {
    "sepID": "2024-01-01T10:00:00-SEP-001",
    "eventTime": "2024-01-01T10:00Z",
    "instruments": [
      {"displayName": "GOES-16: SEISS/SGPS"}
    ]
  }
]`

const hssJSON = `[
  {
    "hssID": "2024-01-01T06:00:00-HSS-001",
    "eventTime": "2024-01-01T06:00Z"
  }
]`

const notificationsJSON = `[
  {
    "messageType": "FLR",
    "messageID": "20240101-AL-001",
    "messageURL": "https://kauai.ccmc.gsfc.nasa.gov/DONKI/view/Alert/12345",
    "messageBody": "## FAST WARNING MESSAGE - SOLAR FLARE...",
    "messageIssueTime": "2024-01-01T12:30Z"
  }
]`

func newTestClient(ts *httptest.Server) *nasadonki.Client {
	cfg := nasadonki.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return nasadonki.NewClient(cfg)
}

func TestFlaresParsesResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, flaresJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	flares, err := c.Flares(context.Background(), "2024-01-01", "2024-01-10")
	if err != nil {
		t.Fatal(err)
	}
	if len(flares) != 1 {
		t.Fatalf("len(flares) = %d, want 1", len(flares))
	}
	f := flares[0]
	if f.ID != "2024-01-01T12:00:00-FLR-001" {
		t.Errorf("ID = %q", f.ID)
	}
	if f.ClassType != "M2.3" {
		t.Errorf("ClassType = %q, want M2.3", f.ClassType)
	}
	if f.SourceLocation != "S10W10" {
		t.Errorf("SourceLocation = %q, want S10W10", f.SourceLocation)
	}
	if len(f.LinkedEvents) != 1 || f.LinkedEvents[0] != "2024-01-01T14:00:00-CME-001" {
		t.Errorf("LinkedEvents = %v", f.LinkedEvents)
	}
}

func TestFlaresSendsAPIKey(t *testing.T) {
	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = fmt.Fprint(w, flaresJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Flares(context.Background(), "2024-01-01", "2024-01-10")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotQuery, "api_key=") {
		t.Errorf("api_key not in query: %s", gotQuery)
	}
}

func TestCMEParsesResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, cmesJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	cmes, err := c.CMEs(context.Background(), "2024-01-01", "2024-01-07")
	if err != nil {
		t.Fatal(err)
	}
	if len(cmes) != 1 {
		t.Fatalf("len(cmes) = %d, want 1", len(cmes))
	}
	cme := cmes[0]
	if cme.ID != "2024-01-01T14:00:00-CME-001" {
		t.Errorf("ID = %q", cme.ID)
	}
	if cme.SourceLocation != "N10E20" {
		t.Errorf("SourceLocation = %q", cme.SourceLocation)
	}
	if len(cme.Instruments) != 1 || cme.Instruments[0] != "SOHO: LASCO/C2" {
		t.Errorf("Instruments = %v", cme.Instruments)
	}
}

func TestSEPParsesResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, sepsJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	seps, err := c.SEPs(context.Background(), "2024-01-01", "2024-01-31")
	if err != nil {
		t.Fatal(err)
	}
	if len(seps) != 1 {
		t.Fatalf("len(seps) = %d, want 1", len(seps))
	}
	s := seps[0]
	if s.ID != "2024-01-01T10:00:00-SEP-001" {
		t.Errorf("ID = %q", s.ID)
	}
	if s.EventTime != "2024-01-01T10:00Z" {
		t.Errorf("EventTime = %q", s.EventTime)
	}
	if len(s.Instruments) != 1 || s.Instruments[0] != "GOES-16: SEISS/SGPS" {
		t.Errorf("Instruments = %v", s.Instruments)
	}
}

func TestHSSParsesResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, hssJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	hsss, err := c.HSSs(context.Background(), "2024-01-01", "2024-01-31")
	if err != nil {
		t.Fatal(err)
	}
	if len(hsss) != 1 {
		t.Fatalf("len(hsss) = %d, want 1", len(hsss))
	}
	h := hsss[0]
	if h.ID != "2024-01-01T06:00:00-HSS-001" {
		t.Errorf("ID = %q", h.ID)
	}
	if h.EventTime != "2024-01-01T06:00Z" {
		t.Errorf("EventTime = %q", h.EventTime)
	}
}

func TestNotificationsParsesResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, notificationsJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	notifs, err := c.Notifications(context.Background(), "2024-01-01", "2024-01-07")
	if err != nil {
		t.Fatal(err)
	}
	if len(notifs) != 1 {
		t.Fatalf("len(notifs) = %d, want 1", len(notifs))
	}
	n := notifs[0]
	if n.MessageType != "FLR" {
		t.Errorf("MessageType = %q, want FLR", n.MessageType)
	}
	if n.MessageID != "20240101-AL-001" {
		t.Errorf("MessageID = %q", n.MessageID)
	}
	if n.MessageIssueTime != "2024-01-01T12:30Z" {
		t.Errorf("MessageIssueTime = %q", n.MessageIssueTime)
	}
}

func TestNullResponseReturnsEmpty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, "null")
	}))
	defer ts.Close()

	c := newTestClient(ts)
	flares, err := c.Flares(context.Background(), "2024-01-01", "2024-01-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(flares) != 0 {
		t.Errorf("len(flares) = %d, want 0 for null response", len(flares))
	}
}

func TestRetriesOn500(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = fmt.Fprint(w, flaresJSON)
	}))
	defer ts.Close()

	cfg := nasadonki.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := nasadonki.NewClient(cfg)

	_, err := c.Flares(context.Background(), "2024-01-01", "2024-01-10")
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}
