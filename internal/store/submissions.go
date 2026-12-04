package store

import "time"

// SubmissionField is one captured (non-secret) landing-form field. ValueEnc is
// AES-GCM ciphertext (auth.Encrypt) — the database never holds plaintext PII.
type SubmissionField struct {
	Name     string
	ValueEnc []byte
}

// RecordSubmissionFields stores the non-secret fields of one form submission.
// All rows share the same `at` timestamp so the admin view can group the
// fields back into a single submission.
func (s *Store) RecordSubmissionFields(c ctx, campaignID, resultID string, fields []SubmissionField, at time.Time) error {
	for _, f := range fields {
		if _, err := s.db.Exec(c,
			`INSERT INTO submission_fields (campaign_id, result_id, field, value_enc, created_at)
			 VALUES ($1,$2,$3,$4,$5)`,
			campaignID, resultID, f.Name, f.ValueEnc, at); err != nil {
			return err
		}
	}
	return nil
}

// SubmissionRow is one stored field joined to its target for the admin view.
type SubmissionRow struct {
	Email     string
	ResultID  string
	Field     string
	ValueEnc  []byte
	CreatedAt time.Time
}

// ListSubmissionFields returns the campaign's captured submission fields,
// newest submission first. Bounded so a very active campaign cannot render an
// unbounded admin page.
func (s *Store) ListSubmissionFields(c ctx, campaignID string) ([]SubmissionRow, error) {
	rows, err := s.db.Query(c,
		`SELECT coalesce(t.email,'(naməlum)'), sf.result_id::text, sf.field, sf.value_enc, sf.created_at
		   FROM submission_fields sf
		   LEFT JOIN campaign_results r ON r.id = sf.result_id
		   LEFT JOIN targets t ON t.id = r.target_id
		  WHERE sf.campaign_id=$1
		  ORDER BY sf.created_at DESC, sf.field
		  LIMIT 2000`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SubmissionRow
	for rows.Next() {
		var r SubmissionRow
		if err := rows.Scan(&r.Email, &r.ResultID, &r.Field, &r.ValueEnc, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
