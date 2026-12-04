package report

import (
	"testing"
	"time"
)

func TestOriginOf(t *testing.T) {
	cases := []struct {
		ip, want string
	}{
		{"10.30.22.5", "Daxili"},
		{"192.168.1.10", "Daxili"},
		{"172.16.0.1", "Daxili"},
		{"127.0.0.1", "Daxili"},
		{"169.254.1.1", "Daxili"}, // link-local
		{"fc00::1", "Daxili"},     // IPv6 unique-local
		{"85.132.90.11", "Xarici"},
		{"8.8.8.8", "Xarici"},
		{"2001:4860:4860::8888", "Xarici"},
		{"", "—"},
		{"not-an-ip", "—"},
	}
	for _, c := range cases {
		if got := originOf(c.ip); got != c.want {
			t.Errorf("originOf(%q) = %q, want %q", c.ip, got, c.want)
		}
	}
}

func TestCountOrigins(t *testing.T) {
	rows := []ActivityRow{
		{Type: "email_opened", IP: "10.0.0.1"},
		{Type: "email_opened", IP: "85.1.2.3"},
		{Type: "email_opened"}, // no IP
		{Type: "email_opened", IP: "192.168.0.5"},
		{Type: "link_clicked", IP: "85.9.9.9"},
	}
	c := countOrigins(rows, "email_opened")
	if c.internal != 2 || c.external != 1 || c.none != 1 {
		t.Errorf("got %+v", c)
	}
	if c.total() != 4 {
		t.Errorf("total = %d, want 4", c.total())
	}
}

func TestQuarterStart(t *testing.T) {
	loc := time.FixedZone("AZ", 4*3600)
	cases := []struct {
		in, want string
	}{
		{"2026-11-23 14:07:11", "2026-11-23 14:00:00"},
		{"2026-11-23 14:15:00", "2026-11-23 14:15:00"},
		{"2026-11-23 14:59:59", "2026-11-23 14:45:00"},
		{"2026-11-23 00:14:00", "2026-11-23 00:00:00"},
		{"2026-11-23 23:45:30", "2026-11-23 23:45:00"},
	}
	for _, c := range cases {
		in, _ := time.ParseInLocation("2006-01-02 15:04:05", c.in, loc)
		want, _ := time.ParseInLocation("2006-01-02 15:04:05", c.want, loc)
		if got := quarterStart(in); !got.Equal(want) {
			t.Errorf("quarterStart(%s) = %s, want %s", c.in, got, want)
		}
	}
}

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, time.UTC)
	if err != nil {
		panic(err)
	}
	return t
}

func TestOpenClickBucketsSpansQuietQuarters(t *testing.T) {
	rows := []ActivityRow{
		{Type: "email_opened", CreatedAt: at("2026-11-23 09:02")},
		{Type: "link_clicked", CreatedAt: at("2026-11-23 09:04")},
		{Type: "email_opened", CreatedAt: at("2026-11-23 09:40")},
		{Type: "email_sent", CreatedAt: at("2026-11-23 10:30")}, // must be ignored
	}
	b := openClickBuckets(rows)
	if len(b) != 3 { // 09:00, 09:15, 09:30 — the 09:40 event lands in the 09:30 quarter
		t.Fatalf("got %d buckets, want 3: %+v", len(b), b)
	}
	if b[0].count != 2 || b[1].count != 0 || b[2].count != 1 {
		t.Errorf("unexpected bucket counts: %+v", b)
	}
}

func TestOpenClickBucketsEmpty(t *testing.T) {
	if b := openClickBuckets([]ActivityRow{{Type: "email_sent"}}); b != nil {
		t.Errorf("no open/click events must yield no buckets, got %+v", b)
	}
}

func TestPeakAndQuiet(t *testing.T) {
	b := []activityBucket{
		{start: at("2026-11-23 09:00"), count: 2},
		{start: at("2026-11-23 09:15"), count: 0},
		{start: at("2026-11-23 09:30"), count: 7},
		{start: at("2026-11-23 09:45"), count: 1},
	}
	peak, quiet, hasQuiet := peakAndQuiet(b)
	if !peak.start.Equal(at("2026-11-23 09:30")) || peak.count != 7 {
		t.Errorf("peak = %+v", peak)
	}
	// The all-zero quarter is NOT the minimum — 09:45 with 1 event is.
	if !hasQuiet || !quiet.start.Equal(at("2026-11-23 09:45")) || quiet.count != 1 {
		t.Errorf("quiet = %+v, hasQuiet=%v", quiet, hasQuiet)
	}

	// Single non-zero bucket: no distinct quiet quarter.
	peak, quiet, hasQuiet = peakAndQuiet([]activityBucket{{start: at("2026-11-23 09:00"), count: 3}})
	if !peak.start.Equal(at("2026-11-23 09:00")) || hasQuiet || !quiet.start.IsZero() {
		t.Errorf("single bucket: peak=%+v quiet=%+v hasQuiet=%v", peak, quiet, hasQuiet)
	}

	// No buckets at all.
	if _, _, hasQuiet := peakAndQuiet(nil); hasQuiet {
		t.Error("empty input must report no quiet")
	}
}
