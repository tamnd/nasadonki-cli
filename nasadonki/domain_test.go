package nasadonki

import (
	"testing"
)

// These tests are offline: they exercise the domain's metadata and pure string
// functions which need no network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "nasadonki" {
		t.Errorf("Scheme = %q, want nasadonki", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "donki" {
		t.Errorf("Identity.Binary = %q, want donki", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	typ, id, err := Domain{}.Classify("2024-01-01T12:00:00-FLR-001")
	if err != nil {
		t.Fatalf("Classify error: %v", err)
	}
	if typ != "event" {
		t.Errorf("type = %q, want event", typ)
	}
	if id != "2024-01-01T12:00:00-FLR-001" {
		t.Errorf("id = %q", id)
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("event", "12345")
	if err != nil {
		t.Fatalf("Locate error: %v", err)
	}
	want := "https://kauai.ccmc.gsfc.nasa.gov/DONKI/view/Alert/12345"
	if got != want {
		t.Errorf("Locate = %q, want %q", got, want)
	}
}
