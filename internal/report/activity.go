package report

import (
	"net"
	"time"
)

// eventLabel maps a raw event type to its Azerbaijani display label.
func eventLabel(typ string) string {
	switch typ {
	case "email_sent":
		return "Göndərildi"
	case "email_opened":
		return "Açıldı"
	case "link_clicked":
		return "Kliklədi"
	case "data_submitted":
		return "Məlumat verdi"
	case "email_reported":
		return "Bildirdi"
	default:
		return typ
	}
}

// eventColor mirrors the funnel colours so the journal reads consistently with
// the summary bars above it.
func eventColor(typ string) [3]int {
	switch typ {
	case "email_opened":
		return colInfo
	case "link_clicked":
		return colWarn
	case "data_submitted":
		return colCrit
	case "email_reported":
		return colOK
	default:
		return colNeutral
	}
}

// originOf classifies a recorded client IP for the internal/external breakdown.
// An empty or unparseable IP yields "—" (the event carried no source, e.g. the
// IMAP-driven "reported" entry). Anything not publicly routable — RFC1918
// private space, loopback, link-local — counts as "Daxili": those hits reached
// the listener from inside the LAN.
func originOf(ip string) string {
	if ip == "" {
		return "—"
	}
	p := net.ParseIP(ip)
	if p == nil {
		return "—"
	}
	if p.IsPrivate() || p.IsLoopback() || p.IsLinkLocalUnicast() || p.IsLinkLocalMulticast() {
		return "Daxili"
	}
	return "Xarici"
}

// originCount is the internal/external/none split for one event type.
type originCount struct {
	internal, external, none int
}

func (c originCount) total() int { return c.internal + c.external + c.none }

func countOrigins(rows []ActivityRow, typ string) originCount {
	var c originCount
	for _, r := range rows {
		if r.Type != typ {
			continue
		}
		switch originOf(r.IP) {
		case "Daxili":
			c.internal++
		case "Xarici":
			c.external++
		default:
			c.none++
		}
	}
	return c
}

// activityBucket is one 15-minute window of open/click activity.
type activityBucket struct {
	start time.Time
	count int
}

// quarterStart rounds a time down to its 15-minute boundary in its own
// location (built via Date, so it works even for :45-offset time zones where
// time.Truncate on absolute UTC would misalign the grid).
func quarterStart(t time.Time) time.Time {
	y, m, d := t.Date()
	h, min, _ := t.Clock()
	return time.Date(y, m, d, h, min/15*15, 0, 0, t.Location())
}

// openClickBuckets groups open/click events into 15-minute buckets spanning the
// first through the last such event. Quiet quarters INSIDE the window appear
// with a zero bar — otherwise "the quietest quarter" would be meaningless when
// activity is concentrated in part of the day.
func openClickBuckets(rows []ActivityRow) []activityBucket {
	counts := map[time.Time]int{}
	var first, last time.Time
	for _, r := range rows {
		if r.Type != "email_opened" && r.Type != "link_clicked" {
			continue
		}
		q := quarterStart(r.CreatedAt)
		counts[q]++
		if first.IsZero() || q.Before(first) {
			first = q
		}
		if q.After(last) {
			last = q
		}
	}
	if len(counts) == 0 {
		return nil
	}
	var out []activityBucket
	for q := first; !q.After(last); q = q.Add(15 * time.Minute) {
		out = append(out, activityBucket{start: q, count: counts[q]})
	}
	return out
}

// peakAndQuiet locates the busiest and the quietest NON-ZERO quarter. The
// all-zero minimum would be trivial — before the first delivery every quarter
// is empty — so it is reported only when a distinct quiet quarter exists.
func peakAndQuiet(b []activityBucket) (peak, quiet activityBucket, hasQuiet bool) {
	if len(b) == 0 {
		return
	}
	peak = b[0]
	quiet = b[0]
	quiet.count = int(^uint(0) >> 1) // max int
	for _, x := range b {
		if x.count > peak.count {
			peak = x
		}
		if x.count > 0 && x.count < quiet.count {
			quiet = x
		}
	}
	hasQuiet = quiet.count != int(^uint(0)>>1) && !quiet.start.Equal(peak.start)
	if !hasQuiet {
		quiet = activityBucket{}
	}
	return
}
