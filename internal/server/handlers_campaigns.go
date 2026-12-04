package server

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"prophish/internal/auth"
	"prophish/internal/models"
)

// listenerData computes the listener-location recommendation for the campaign
// form: whether hosting the listener directly on this host is viable (cached
// detection, ≤3s on a cold cache) and the host's public URL. The URL is always
// derived live — never hardcoded: inbound-verified public IP → configured
// global default → this host's own outbound IP on the PUBLIC tracking port.
func (s *Server) listenerData(r *http.Request) (recommend bool, hostURL string) {
	if s.detector != nil {
		res := s.detector.Detect(r.Context())
		recommend = res.Viable
		if res.PublicIP != "" && res.Viable {
			hostURL = "http://" + res.PublicIP
		}
	}
	// A loopback/localhost global base URL is NEVER a valid "host" listener target:
	// it would point every tracking link at the RECIPIENT's own machine, so opens
	// and clicks never register. Ignore it here and derive this host's real LAN
	// address below instead ("on this host" means reachable at this host's network
	// address, not at the target's loopback).
	if hostURL == "" && !isLoopbackBaseURL(s.cfg.PublicBaseURL) {
		hostURL = s.cfg.PublicBaseURL
	}
	if hostURL == "" {
		// Best-effort: this host's own LAN/outbound IP on the PUBLIC tracking
		// port. NEVER r.Host — that is the admin UI's address (admin port, and
		// often 127.0.0.1 over an SSH tunnel), which carries no /t /p /s routes,
		// so tracking links would 404. This value is reachable by targets only
		// if the public port is published to them (LAN) — the UI says as much.
		if ip := outboundIP(); ip != "" {
			hostURL = "http://" + net.JoinHostPort(ip, publicPort(s.cfg.PublicAddr))
		}
	}
	return recommend, hostURL
}

// isLoopbackBaseURL reports whether a configured base URL points at the local
// loopback (localhost / 127.0.0.0/8 / ::1). Such a URL is only ever reachable
// from this host itself, so it must not be pinned as a "host" listener URL that
// a target on another machine is expected to load.
func isLoopbackBaseURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	if i := strings.Index(raw, "://"); i >= 0 {
		raw = raw[i+3:]
	}
	if i := strings.IndexAny(raw, "/?#"); i >= 0 {
		raw = raw[:i]
	}
	host := raw
	if h, _, err := net.SplitHostPort(raw); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

// outboundIP returns this host's primary outbound IP (the source address the
// kernel would use to reach the internet), or "" if it cannot be determined.
// The UDP "dial" sends no packets — it only resolves the routing source
// address — so it works even when the target is unreachable.
func outboundIP() string {
	c, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer c.Close()
	if a, ok := c.LocalAddr().(*net.UDPAddr); ok && a.IP != nil {
		return a.IP.String()
	}
	return ""
}

// publicPort extracts the port from the public listener address
// (PROPHISH_PUBLIC_ADDR, e.g. "0.0.0.0:8080" -> "8080"), defaulting to "8080".
func publicPort(addr string) string {
	if _, port, err := net.SplitHostPort(addr); err == nil && port != "" {
		return port
	}
	return "8080"
}

// campaignPageData gathers everything the campaigns page (list + create form)
// needs. Sel holds the currently-submitted selections so the form can be
// re-rendered with the operator's choices intact after a validation error.
func (s *Server) campaignPageData(r *http.Request) map[string]any {
	camps, _ := s.store.ListCampaigns(r.Context(), true)
	clients, _ := s.store.ListClients(r.Context())
	auths, _ := s.store.ListAllAuthorizations(r.Context())
	groups, _ := s.store.ListAllGroups(r.Context())
	tmpls, _ := s.store.ListTemplates(r.Context())
	pages, _ := s.store.ListLandingPages(r.Context())
	profiles, _ := s.store.ListSendingProfiles(r.Context())
	recommend, hostURL := s.listenerData(r)
	mode := "cloudflare"
	if recommend {
		mode = "host"
	}
	return map[string]any{
		"Campaigns": camps, "Clients": clients, "Authorizations": auths,
		"Groups": groups, "Templates": tmpls, "Pages": pages, "Profiles": profiles,
		"GlobalPublicURL": s.cfg.PublicBaseURL,
		"RecommendHost":   recommend,
		"HostPublicURL":   hostURL,
		"ListenerMode":    mode,
		"Sel":             map[string]any{"Name": "", "ClientID": "", "AuthID": "", "TemplateID": "", "PageID": "", "ProfileID": "", "GroupIDs": map[string]bool{}, "PublicBaseURL": "", "Kind": "local", "RedirectURL": "", "TrackOpens": true, "TrustedDelivery": false, "Route": "external"},
	}
}

// resolveListenerMode turns the form's listener-location choice into the
// campaign's public_base_url + tunnel flag: host → the derived host URL pinned,
// cloudflare → a fresh managed quick tunnel, custom → the sanitized manual URL.
func (s *Server) resolveListenerMode(r *http.Request) (publicURL string, wantTunnel bool, mode string, ok bool) {
	mode = r.FormValue("listener_mode")
	switch mode {
	case "host":
		_, hostURL := s.listenerData(r)
		return hostURL, false, mode, true
	case "custom":
		u, uok := sanitizePublicBaseURL(r.FormValue("public_base_url"))
		return u, false, mode, uok
	default:
		mode = "cloudflare"
		return "", true, mode, true
	}
}

// sanitizePublicBaseURL validates the per-campaign public URL override: blank
// is fine (falls back to the global default), otherwise it must be an
// http(s):// URL; the trailing slash is stripped so link builders can append.
func sanitizePublicBaseURL(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", true
	}
	if !strings.HasPrefix(v, "http://") && !strings.HasPrefix(v, "https://") {
		return "", false
	}
	return strings.TrimRight(v, "/"), true
}

// sanitizeRedirectURL validates a "public" campaign's real destination URL. It is
// REQUIRED (blank is invalid) and must be an http(s):// URL. Unlike the listener
// base URL, the full path/query is kept verbatim (no trailing-slash trimming) so
// a deep link to the real site is preserved exactly.
func sanitizeRedirectURL(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", false
	}
	if !strings.HasPrefix(v, "http://") && !strings.HasPrefix(v, "https://") {
		return "", false
	}
	return v, true
}

func (s *Server) handleCampaignsList(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "campaigns.html", s.campaignPageData(r))
}

// handleCampaignsBulkDelete permanently deletes the campaigns whose IDs were
// checked on the dashboard. Each campaign's in-flight send is cancelled and its
// managed tunnel stopped first, so nothing keeps running for a gone campaign;
// the DB rows (and their results/events) go via ON DELETE CASCADE.
func (s *Server) handleCampaignsBulkDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	n := 0
	for _, id := range r.Form["campaign_ids"] {
		if strings.TrimSpace(id) == "" {
			continue
		}
		s.launcher.Cancel(id)
		if s.tunnels != nil {
			s.tunnels.Stop(id)
		}
		if err := s.store.DeleteCampaign(r.Context(), id); err != nil {
			log.Printf("bulk delete campaign %s: %v", id, err)
			continue
		}
		n++
	}
	if n > 0 {
		s.audit(r, "campaign.delete", "campaign", "", fmt.Sprintf("%d deleted", n))
	}
	s.flashOK(r, s.tf(r, "flash.campaigns_deleted", n))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleCampaignCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/campaigns", http.StatusSeeOther)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	clientID := r.FormValue("client_id")
	authID := r.FormValue("authorization_id")
	templateID := r.FormValue("template_id")
	pageID := r.FormValue("landing_page_id")
	profileID := r.FormValue("sending_profile_id")
	groupIDs := r.Form["group_ids"]
	kind := r.FormValue("kind")
	if kind != "public" && kind != "external" {
		kind = "local"
	}
	trackOpens := r.FormValue("track_opens") == "on"
	trustedDelivery := r.FormValue("delivery_trust") == "trusted"
	deliveryRoute := "external"
	if r.FormValue("delivery_route") == "internal" {
		deliveryRoute = "internal"
	}
	redirectInput := strings.TrimSpace(r.FormValue("redirect_url"))
	publicURL, wantTunnel, listenerMode, urlOK := s.resolveListenerMode(r)

	// On any validation failure, re-render the page with a clear Azerbaijani
	// message AND the operator's selections preserved (instead of a blank 400).
	fail := func(msg string) {
		data := s.campaignPageData(r)
		data["Error"] = msg
		data["ListenerMode"] = listenerMode
		data["Sel"] = map[string]any{
			"Name": name, "ClientID": clientID, "AuthID": authID,
			"TemplateID": templateID, "PageID": pageID, "ProfileID": profileID,
			"GroupIDs": strset(groupIDs), "PublicBaseURL": r.FormValue("public_base_url"),
			"Kind": kind, "RedirectURL": redirectInput, "TrackOpens": trackOpens, "TrustedDelivery": trustedDelivery, "Route": deliveryRoute,
			"VPSURL": r.FormValue("vps_url"),
		}
		s.render(w, r, http.StatusBadRequest, "campaigns.html", data)
	}

	if name == "" || clientID == "" || authID == "" || templateID == "" || profileID == "" || len(groupIDs) == 0 {
		fail("Bütün sahələri doldurun və ən azı bir hədəf qrupu seçin.")
		return
	}
	// Destination depends on the kind: local → landing page; public → real
	// redirect URL; external → VPS pull config (links point straight at the
	// VPS, so publicURL becomes the VPS URL and no tunnel is started).
	pageArg, redirectArg := pageID, ""
	var vpsURL string
	var vpsEnc []byte
	switch kind {
	case "public":
		u, rok := sanitizeRedirectURL(redirectInput)
		if !rok {
			fail("Public rejim üçün http:// və ya https:// ilə başlayan real URL daxil edin.")
			return
		}
		pageArg, redirectArg = "", u
	case "external":
		u, enc, msg := s.parseExternalConfig(r, "")
		if msg != "" {
			fail(msg)
			return
		}
		pageArg = ""
		vpsURL, vpsEnc = u, enc
		publicURL, wantTunnel = u, false
	default:
		if pageID == "" {
			fail("Açılış səhifəsi seçin və ya Public rejimə keçin.")
			return
		}
	}
	if !urlOK {
		fail("Public URL http:// və ya https:// ilə başlamalıdır.")
		return
	}
	// Validate the authorization belongs to the chosen client.
	auths, _ := s.store.ListAuthorizations(r.Context(), clientID)
	if !containsAuth(auths, authID) {
		fail("Seçilən icazə bu müştəriyə aid deyil.")
		return
	}
	// Validate every selected group belongs to the chosen client.
	clientGroups, _ := s.store.ListGroups(r.Context(), clientID)
	allowed := map[string]bool{}
	for _, g := range clientGroups {
		allowed[g.ID] = true
	}
	for _, gid := range groupIDs {
		if !allowed[gid] {
			fail("Seçilən qrup bu müştəriyə aid deyil.")
			return
		}
	}

	// Resolve recipients BEFORE creating the campaign so an empty selection does
	// not leave an un-sendable draft behind.
	targetIDs, _ := s.store.TargetIDsForGroups(r.Context(), groupIDs)
	if len(targetIDs) == 0 {
		fail("Seçilmiş qrup(lar)da işçi yoxdur — əvvəlcə işçi əlavə edin.")
		return
	}

	campaignID, err := s.store.CreateCampaign(r.Context(), clientID, authID, name, templateID, pageArg, profileID, s.currentUserID(r), publicURL, kind, redirectArg, deliveryRoute, vpsURL, vpsEnc, wantTunnel, trackOpens, trustedDelivery)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	tokens := make([]string, len(targetIDs))
	for i := range tokens {
		tokens[i] = auth.NewToken()
	}
	if err := s.store.CreateResults(r.Context(), campaignID, targetIDs, tokens); err != nil {
		http.Error(w, "could not create results", http.StatusInternalServerError)
		return
	}

	s.audit(r, "campaign.create", "campaign", campaignID, name)
	if wantTunnel && s.tunnels != nil {
		if err := s.tunnels.Start(campaignID); err != nil {
			s.flashErr(r, "Kampaniya yaradıldı, amma tunnel başladıla bilmədi: "+err.Error())
			http.Redirect(w, r, "/campaigns/"+campaignID, http.StatusSeeOther)
			return
		}
		s.flashOK(r, "Kampaniya yaradıldı — tunnel başladılır, URL bir neçə saniyəyə hazır olur.")
		http.Redirect(w, r, "/campaigns/"+campaignID, http.StatusSeeOther)
		return
	}
	s.flashOK(r, "Kampaniya yaradıldı (qaralama). İndi onu işə sala və ya planlaşdıra bilərsiniz.")
	http.Redirect(w, r, "/campaigns/"+campaignID, http.StatusSeeOther)
}

func strset(ss []string) map[string]bool {
	m := map[string]bool{}
	for _, s := range ss {
		m[s] = true
	}
	return m
}

// parseExternalConfig validates the 'external' (VPS pull) campaign settings.
// On EDIT an empty token field preserves the stored one (the form never echoes
// the secret back); on create the token is required. The token is encrypted
// with the deployment credential key, exactly like SMTP/IMAP secrets.
func (s *Server) parseExternalConfig(r *http.Request, editID string) (string, []byte, string) {
	u, ok := sanitizeRedirectURL(strings.TrimSpace(r.FormValue("vps_url")))
	if !ok {
		return "", nil, "Xarici VPS üçün https:// (və ya http://) ilə başlayan server ünvanı daxil edin."
	}
	tok := strings.TrimSpace(r.FormValue("vps_token"))
	if tok == "" && editID != "" {
		_, existing, err := s.store.GetVPSPullSecret(r.Context(), editID)
		if err == nil && len(existing) > 0 {
			return u, existing, ""
		}
	}
	if tok == "" {
		return "", nil, "VPS API açarını daxil edin (VPS-dəki PROPHISH_API_TOKEN ilə eyni)."
	}
	enc, err := auth.Encrypt(s.cfg.EncryptionKey, []byte(tok))
	if err != nil {
		return "", nil, "API açarı şifrələnmədi."
	}
	return u, enc, ""
}

// handleCampaignEditForm renders the create form pre-filled for a DRAFT campaign.
func (s *Server) handleCampaignEditForm(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	camp, err := s.store.GetCampaign(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if camp.Status != "draft" {
		s.flashErr(r, "Yalnız qaralama (draft) kampaniyanı redaktə etmək olar.")
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}
	gids, _ := s.store.CampaignGroupIDs(r.Context(), id)
	data := s.campaignPageData(r)
	data["EditID"] = id
	data["TunnelManaged"] = camp.TunnelManaged
	// Hazırki rejim: idarə olunan tunnel → cloudflare; törədilmiş host URL-i ilə
	// üst-üstə düşən override → host; qalan boş olmayan override → xüsusi.
	mode := data["ListenerMode"].(string)
	if camp.TunnelManaged {
		mode = "cloudflare"
	} else if camp.PublicBaseURL != "" {
		mode = "custom"
		if camp.PublicBaseURL == data["HostPublicURL"] {
			mode = "host"
		}
	}
	data["ListenerMode"] = mode
	data["Sel"] = map[string]any{
		"Name": camp.Name, "ClientID": camp.ClientID, "AuthID": camp.AuthorizationID,
		"TemplateID": camp.TemplateID, "PageID": camp.LandingPageID, "ProfileID": camp.SendingProfileID,
		"GroupIDs": strset(gids), "PublicBaseURL": camp.PublicBaseURL,
		"Kind": camp.Kind, "RedirectURL": camp.RedirectURL, "TrackOpens": camp.TrackOpens,
		"TrustedDelivery": camp.TrustedDelivery, "Route": camp.DeliveryRoute,
		"VPSURL": camp.VPSPullURL,
	}
	s.render(w, r, http.StatusOK, "campaigns.html", data)
}

// handleCampaignUpdate reconfigures a DRAFT campaign and regenerates its per-target
// results for the (possibly changed) groups. Launched campaigns are immutable.
func (s *Server) handleCampaignUpdate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	camp, err := s.store.GetCampaign(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if camp.Status != "draft" {
		s.flashErr(r, "Yalnız qaralama (draft) kampaniyanı redaktə etmək olar.")
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}
	_ = r.ParseForm()
	name := strings.TrimSpace(r.FormValue("name"))
	clientID := r.FormValue("client_id")
	authID := r.FormValue("authorization_id")
	templateID := r.FormValue("template_id")
	pageID := r.FormValue("landing_page_id")
	profileID := r.FormValue("sending_profile_id")
	groupIDs := r.Form["group_ids"]
	kind := r.FormValue("kind")
	if kind != "public" && kind != "external" {
		kind = "local"
	}
	trackOpens := r.FormValue("track_opens") == "on"
	trustedDelivery := r.FormValue("delivery_trust") == "trusted"
	deliveryRoute := "external"
	if r.FormValue("delivery_route") == "internal" {
		deliveryRoute = "internal"
	}
	redirectInput := strings.TrimSpace(r.FormValue("redirect_url"))
	publicURL, wantTunnel, listenerMode, urlOK := s.resolveListenerMode(r)

	fail := func(msg string) {
		data := s.campaignPageData(r)
		data["Error"] = msg
		data["EditID"] = id
		data["ListenerMode"] = listenerMode
		data["Sel"] = map[string]any{
			"Name": name, "ClientID": clientID, "AuthID": authID,
			"TemplateID": templateID, "PageID": pageID, "ProfileID": profileID,
			"GroupIDs": strset(groupIDs), "PublicBaseURL": r.FormValue("public_base_url"),
			"Kind": kind, "RedirectURL": redirectInput, "TrackOpens": trackOpens, "TrustedDelivery": trustedDelivery, "Route": deliveryRoute,
			"VPSURL": r.FormValue("vps_url"),
		}
		s.render(w, r, http.StatusBadRequest, "campaigns.html", data)
	}

	if name == "" || clientID == "" || authID == "" || templateID == "" || profileID == "" || len(groupIDs) == 0 {
		fail("Bütün sahələri doldurun və ən azı bir hədəf qrupu seçin.")
		return
	}
	pageArg, redirectArg := pageID, ""
	var vpsURL string
	var vpsEnc []byte
	switch kind {
	case "public":
		u, rok := sanitizeRedirectURL(redirectInput)
		if !rok {
			fail("Public rejim üçün http:// və ya https:// ilə başlayan real URL daxil edin.")
			return
		}
		pageArg, redirectArg = "", u
	case "external":
		u, enc, msg := s.parseExternalConfig(r, id)
		if msg != "" {
			fail(msg)
			return
		}
		pageArg = ""
		vpsURL, vpsEnc = u, enc
		publicURL, wantTunnel = u, false
	default:
		if pageID == "" {
			fail("Açılış səhifəsi seçin və ya Public rejimə keçin.")
			return
		}
	}
	if !urlOK {
		fail("Public URL http:// və ya https:// ilə başlamalıdır.")
		return
	}
	auths, _ := s.store.ListAuthorizations(r.Context(), clientID)
	if !containsAuth(auths, authID) {
		fail("Seçilən icazə bu müştəriyə aid deyil.")
		return
	}
	clientGroups, _ := s.store.ListGroups(r.Context(), clientID)
	allowed := map[string]bool{}
	for _, g := range clientGroups {
		allowed[g.ID] = true
	}
	for _, gid := range groupIDs {
		if !allowed[gid] {
			fail("Seçilən qrup bu müştəriyə aid deyil.")
			return
		}
	}
	targetIDs, _ := s.store.TargetIDsForGroups(r.Context(), groupIDs)
	if len(targetIDs) == 0 {
		fail("Seçilmiş qrup(lar)da işçi yoxdur.")
		return
	}

	ok, err := s.store.UpdateCampaignConfig(r.Context(), id, name, authID, templateID, pageArg, profileID, publicURL, kind, redirectArg, deliveryRoute, vpsURL, vpsEnc, wantTunnel, trackOpens, trustedDelivery)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	if !ok {
		s.flashErr(r, "Kampaniya artıq qaralama deyil — redaktə edilə bilmədi.")
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}
	// Listener keçidi: Cloudflare-ə keçid təzə tunnel açır; ondan çıxış
	// idarə olunan tunneli dayandırır.
	if s.tunnels != nil && wantTunnel != camp.TunnelManaged {
		if wantTunnel {
			if err := s.tunnels.Start(id); err != nil {
				s.flashErr(r, "Kampaniya yeniləndi, amma tunnel başladıla bilmədi: "+err.Error())
				http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
				return
			}
		} else {
			s.tunnels.Stop(id)
		}
	}
	// A draft has never sent, so clearing and recreating results is safe.
	if err := s.store.DeleteResultsForCampaign(r.Context(), id); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	tokens := make([]string, len(targetIDs))
	for i := range tokens {
		tokens[i] = auth.NewToken()
	}
	if err := s.store.CreateResults(r.Context(), id, targetIDs, tokens); err != nil {
		http.Error(w, "could not create results", http.StatusInternalServerError)
		return
	}
	s.audit(r, "campaign.update", "campaign", id, name)
	s.flashOK(r, "Kampaniya yeniləndi.")
	http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
}

func (s *Server) handleCampaignDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	view, err := s.store.CampaignView(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	filter := parseResultFilter(r)
	stats, _ := s.store.CampaignStats(r.Context(), id)
	camp, _ := s.store.GetCampaign(r.Context(), id)
	events, _ := s.store.ListEventsDetailed(r.Context(), id)
	results, _ := s.store.ListResultsFiltered(r.Context(), id, filter)
	hits, _ := s.store.ListHitsDetailed(r.Context(), id)
	groups, _ := s.store.CampaignStatsByGroup(r.Context(), id)
	campGroups, _ := s.store.CampaignGroups(r.Context(), id)
	subRows, _ := s.store.ListSubmissionFields(r.Context(), id)
	submissions := buildSubmissionViews(subRows, s.cfg.EncryptionKey)
	pct := percentages(stats)
	// RiskLevel is the single source of truth for the band; translate the label
	// per the viewer's language from its status class instead of the raw AZ text.
	_, riskClass := models.RiskLevel(pct.Submitted, pct.Clicked)
	riskKey := "campd.risk_low"
	switch riskClass {
	case "crit":
		riskKey = "campd.risk_high"
	case "warn":
		riskKey = "campd.risk_medium"
	}
	riskLabel := s.t(r, riskKey)
	_, hostURL := s.listenerData(r)
	snap, _ := s.buildCampaignSnapshot(r, id)

	// Filter UI state: localized status options + a query string that the CSV
	// export link reuses so the download mirrors the on-screen filter exactly.
	statusOptions := []map[string]string{
		{"Val": "scheduled", "Label": s.t(r, "campd.st_scheduled")},
		{"Val": "sent", "Label": s.t(r, "campd.f_sent")},
		{"Val": "opened", "Label": s.t(r, "campd.f_opened")},
		{"Val": "clicked", "Label": s.t(r, "campd.f_clicked")},
		{"Val": "submitted", "Label": s.t(r, "campd.f_submitted")},
		{"Val": "reported", "Label": s.t(r, "campd.st_reported")},
		{"Val": "error", "Label": s.t(r, "campd.st_error")},
	}
	filterQS := ""
	if filter.Status != "" || filter.GroupID != "" || filter.Query != "" {
		v := url.Values{}
		if filter.Status != "" {
			v.Set("status", filter.Status)
		}
		if filter.GroupID != "" {
			v.Set("group", filter.GroupID)
		}
		if filter.Query != "" {
			v.Set("q", filter.Query)
		}
		filterQS = "?" + v.Encode()
	}

	s.render(w, r, http.StatusOK, "campaign_detail.html", map[string]any{
		"C":             view,
		"Camp":          camp,
		"HostPublicURL": hostURL,
		"Stats":         stats,
		"Pct":           pct,
		"Events":        events,
		"Hits":          hits,
		"LiveSnapshot":  string(snap),
		"Results":       results,
		"Groups":        groups,
		"CampGroups":    campGroups,
		"Submissions":   submissions,
		"Filter":        filter,
		"StatusOptions": statusOptions,
		"FilterQS":      filterQS,
		"RiskLabel":     riskLabel,
		"RiskClass":     riskClass,
		"NowLocal":      time.Now().Format("2006-01-02T15:04"),
	})
}

// handleCampaignRename changes a campaign's display name only. Reconfiguring a
// campaign's components is intentionally not offered — delete the draft and
// recreate it, so a launched campaign's record stays faithful to what was sent.
func (s *Server) handleCampaignRename(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}
	if err := s.store.RenameCampaign(r.Context(), id, name); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	s.audit(r, "campaign.rename", "campaign", id, name)
	http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
}

func (s *Server) handleCampaignLaunch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	camp, err := s.store.GetCampaign(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if camp.Status != "draft" && camp.Status != "scheduled" {
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}

	// Pre-flight the gates that would otherwise abort the ASYNC launch silently —
	// the launch error only reaches the server log, so the operator is told
	// "sending started" while the campaign quietly stays a relaunchable draft and
	// no mail goes out. Surface the real reason instead.
	//
	// A tunnel-managed ("public" + cloudflared) campaign cannot send until its
	// trycloudflare URL has been scraped into public_base_url. A free quick tunnel
	// can take longer than the engine's 45s wait to provision — or fail with 429 —
	// so refusing here (campaign stays a draft) and telling the operator to wait
	// for the live URL shown on this page and relaunch is clearer than baking dead
	// loopback links or aborting invisibly.
	if camp.TunnelManaged && camp.PublicBaseURL == "" {
		s.flashErr(r, "Cloudflare tunnel URL-i hələ hazır deyil — bu səhifədə tunel linki (https://…trycloudflare.com) görünənə qədər gözləyin, sonra yenidən 'İşə sal' basın. Uzun çəkirsə, quick tunnel limitə (429) düşmüş ola bilər; bir az sonra təkrar cəhd edin və ya sabit public URL istifadə edin.")
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}
	// The written authorization must cover "now"; otherwise the engine refuses to
	// launch. Report that up front instead of hiding it in the log.
	if ok, aerr := s.store.ActiveAuthorizationExists(r.Context(), camp.AuthorizationID, time.Now()); aerr == nil && !ok {
		s.flashErr(r, "İşə salına bilmədi: aktiv avtorizasiya bu anı əhatə etmir — avtorizasiyanın başlama/bitmə tarixlərini yoxlayın.")
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}

	items, _ := s.store.PendingResults(r.Context(), id)
	if len(items) == 0 {
		s.flashErr(r, "Göndəriləcək hədəf yoxdur — kampaniyada boş qrup ola bilər.")
		http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
		return
	}
	s.audit(r, "campaign.launch", "campaign", id, camp.Name)
	s.flashOK(r, "Kampaniya işə salındı — göndərmə başladı.")
	// Run asynchronously so the request returns immediately; the engine re-checks
	// the authorization gate before sending anything.
	go func() {
		if err := s.launcher.Launch(context.Background(), id); err != nil {
			log.Printf("campaign %s launch aborted: %v", id, err)
		}
	}()
	http.Redirect(w, r, "/campaigns/"+id, http.StatusSeeOther)
}

func containsAuth(auths []models.Authorization, id string) bool {
	for _, a := range auths {
		if a.ID == id {
			return true
		}
	}
	return false
}
