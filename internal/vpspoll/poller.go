// Package vpspoll ingests campaign events from an externally hosted form
// server (VPS) over plain OUTBOUND HTTPS. It replaces the Cloudflare-tunnel
// data path for deployments whose landing pages live on a VPS: the email
// links (click/open) point at the VPS domain, the VPS records the events, and
// ProPhish pulls them with an authenticated API — no inbound connectivity to
// ProPhish and no tunnel is needed.
package vpspoll

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"prophish/internal/auth"
	"prophish/internal/store"
)

// Event is one event recorded by the VPS form server.
type Event struct {
	ID     int64             `json:"id"`
	Type   string            `json:"type"` // open | click | submit
	Token  string            `json:"token"`
	IP     string            `json:"ip"`
	UA     string            `json:"ua"`
	Fields map[string]string `json:"fields"`
	TS     string            `json:"ts"`
}

// Poller periodically pulls new events for EVERY active 'external' campaign,
// each with its own VPS URL, API token and high-watermark cursor (stored in
// Postgres, so restarts resume exactly where they stopped).
type Poller struct {
	store    *store.Store
	encKey   []byte
	interval time.Duration
	client   *http.Client
}

func New(st *store.Store, encKey []byte, interval time.Duration) *Poller {
	if interval <= 0 {
		interval = 15 * time.Second
	}
	return &Poller{
		store: st, encKey: encKey, interval: interval,
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

// Run polls until the context is cancelled. Per-campaign errors are logged and
// isolated: one unreachable VPS never blocks the other campaigns, and a VPS
// outage is retried on the next tick.
func (p *Poller) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		targets, err := p.store.ListVPSPullTargets(ctx)
		if err != nil {
			log.Printf("vpspoll: list targets: %v", err)
		}
		for _, t := range targets {
			if err := p.pollTarget(ctx, t); err != nil {
				log.Printf("vpspoll: campaign %s: %v", t.CampaignID, err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *Poller) pollTarget(ctx context.Context, t store.VPSPullTarget) error {
	token, err := auth.Decrypt(p.encKey, t.TokenEnc)
	if err != nil {
		return fmt.Errorf("decrypt api token: %w", err)
	}
	source := "vps:" + t.CampaignID
	cursor, err := p.store.GetPullCursor(ctx, source)
	if err != nil {
		return fmt.Errorf("read cursor: %w", err)
	}
	events, err := p.fetch(ctx, t.URL, string(token), cursor)
	if err != nil {
		return err
	}
	for _, ev := range events {
		p.ingest(ctx, ev)
		// Advance after EVERY event: a crash mid-batch re-reads at most the
		// remaining events, and ingest is idempotent (forward-only status,
		// duplicate events only add log rows).
		if err := p.store.SetPullCursor(ctx, source, ev.ID); err != nil {
			return fmt.Errorf("save cursor: %w", err)
		}
	}
	return nil
}

func (p *Poller) fetch(ctx context.Context, baseURL, token string, after int64) ([]Event, error) {
	u := baseURL + "/api/events?after=" + strconv.FormatInt(after, 10)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch: status %s", resp.Status)
	}
	var payload struct {
		Events []Event `json:"events"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return payload.Events, nil
}

// ingest records one VPS event against its campaign result. Unknown tokens and
// unknown event types are logged and skipped — the cursor still advances, so a
// foreign token can never wedge the pull loop.
func (p *Poller) ingest(ctx context.Context, ev Event) {
	t, err := p.store.ResultByToken(ctx, ev.Token)
	if err != nil {
		log.Printf("vpspoll: unknown token for event %d: %v", ev.ID, err)
		return
	}
	rid := t.ResultID
	switch ev.Type {
	case "open":
		_ = p.store.RecordEvent(ctx, t.CampaignID, &rid, "email_opened", ev.IP, ev.UA)
		_, _ = p.store.AdvanceStatus(ctx, rid, "opened")
	case "click":
		_ = p.store.RecordEvent(ctx, t.CampaignID, &rid, "link_clicked", ev.IP, ev.UA)
		_, _ = p.store.AdvanceStatus(ctx, rid, "clicked")
	case "submit":
		_ = p.store.RecordEvent(ctx, t.CampaignID, &rid, "data_submitted", ev.IP, ev.UA)
		_, _ = p.store.AdvanceStatus(ctx, rid, "submitted")
		p.ingestFields(ctx, t, ev)
	default:
		log.Printf("vpspoll: unknown event type %q (id %d)", ev.Type, ev.ID)
	}
}

// ingestFields stores the submission's non-secret fields encrypted at rest,
// exactly as the public listener does for directly hosted forms.
func (p *Poller) ingestFields(ctx context.Context, t *store.Tracked, ev Event) {
	if len(ev.Fields) == 0 {
		return
	}
	fields := make([]store.SubmissionField, 0, len(ev.Fields))
	for name, value := range ev.Fields {
		b, err := auth.Encrypt(p.encKey, []byte(value))
		if err != nil {
			continue
		}
		fields = append(fields, store.SubmissionField{Name: name, ValueEnc: b})
	}
	if len(fields) > 0 {
		_ = p.store.RecordSubmissionFields(ctx, t.CampaignID, t.ResultID, fields, time.Now())
	}
}
