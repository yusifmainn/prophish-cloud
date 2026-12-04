package store

import "time"

// ResultDetail is a per-target row for the campaign report / CSV export.
type ResultDetail struct {
	Email     string
	FirstName string
	LastName  string
	Position  string
	Status    string
	SentAt    *time.Time
}

// ResultFilter narrows ListResultsFiltered; zero values mean "no filter".
// Status uses the campaign_results lifecycle values; "reported" additionally
// matches the independent reported flag (a target can report AND still be
// at clicked/submitted status).
type ResultFilter struct {
	Status  string
	GroupID string
	Query   string // case-insensitive substring on email / first / last name
}

// ListResultsFiltered returns per-target rows for a campaign, narrowed by f.
// Both the on-screen results table and the CSV export use it, so the export
// always contains exactly what the operator sees on screen.
func (s *Store) ListResultsFiltered(c ctx, campaignID string, f ResultFilter) ([]ResultDetail, error) {
	rows, err := s.db.Query(c,
		`SELECT t.email, coalesce(t.first_name,''), coalesce(t.last_name,''), coalesce(t.position,''),
		        r.status, r.sent_at
		   FROM campaign_results r JOIN targets t ON t.id = r.target_id
		  WHERE r.campaign_id=$1
		    AND ($2 = '' OR r.status = $2 OR ($2 = 'reported' AND r.reported))
		    AND ($3 = '' OR t.group_id::text = $3)
		    AND ($4 = '' OR t.email ILIKE '%'||$4||'%'
		                 OR coalesce(t.first_name,'') ILIKE '%'||$4||'%'
		                 OR coalesce(t.last_name,'')  ILIKE '%'||$4||'%')
		  ORDER BY t.email`, campaignID, f.Status, f.GroupID, f.Query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ResultDetail
	for rows.Next() {
		var d ResultDetail
		if err := rows.Scan(&d.Email, &d.FirstName, &d.LastName, &d.Position, &d.Status, &d.SentAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) ListResultsDetailed(c ctx, campaignID string) ([]ResultDetail, error) {
	return s.ListResultsFiltered(c, campaignID, ResultFilter{})
}

// EventDetail is a single timeline entry (which target did what, when).
type EventDetail struct {
	Email     string
	Type      string
	IP        string
	CreatedAt time.Time
}

func (s *Store) ListEventsDetailed(c ctx, campaignID string) ([]EventDetail, error) {
	rows, err := s.db.Query(c,
		`SELECT coalesce(t.email,'(sistem)'), e.type, coalesce(host(e.ip),''), e.created_at
		   FROM events e
		   LEFT JOIN campaign_results r ON r.id = e.result_id
		   LEFT JOIN targets t ON t.id = r.target_id
		  WHERE e.campaign_id=$1
		  ORDER BY e.created_at DESC
		  LIMIT 500`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EventDetail
	for rows.Next() {
		var d EventDetail
		if err := rows.Scan(&d.Email, &d.Type, &d.IP, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ReportActivityLimit caps how many activity rows feed the client-facing PDF
// report, so PDF generation stays bounded on very large campaigns. It is far
// above any realistic awareness-campaign volume; the report notes truncation.
const ReportActivityLimit = 5000

// ReportActivity is one human activity entry for the client-facing PDF report:
// who did what, when, from which IP and with which client. Only counted human
// event types are included — scanner probe/suspected noise never reaches the
// client document.
type ReportActivity struct {
	Email     string
	Type      string
	IP        string
	UserAgent string
	CreatedAt time.Time
}

// ListReportActivity returns the campaign's human activity (sent/opened/
// clicked/submitted/reported), oldest first, for the PDF report.
func (s *Store) ListReportActivity(c ctx, campaignID string) ([]ReportActivity, error) {
	rows, err := s.db.Query(c,
		`SELECT coalesce(t.email,'(sistem)'), e.type, coalesce(host(e.ip),''), coalesce(e.user_agent,''), e.created_at
		   FROM events e
		   LEFT JOIN campaign_results r ON r.id = e.result_id
		   LEFT JOIN targets t ON t.id = r.target_id
		  WHERE e.campaign_id=$1
		    AND e.type IN ('email_sent','email_opened','link_clicked','data_submitted','email_reported')
		  ORDER BY e.created_at ASC
		  LIMIT $2`, campaignID, ReportActivityLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReportActivity
	for rows.Next() {
		var a ReportActivity
		if err := rows.Scan(&a.Email, &a.Type, &a.IP, &a.UserAgent, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
