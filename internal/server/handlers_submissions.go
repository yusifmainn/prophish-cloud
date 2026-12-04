package server

import (
	"time"

	"prophish/internal/auth"
	"prophish/internal/store"
)

// submissionView is one form submission on the campaign detail screen: the
// target, when, and its captured non-secret fields.
type submissionView struct {
	Email  string
	At     time.Time
	Fields []submissionFieldView
}

type submissionFieldView struct {
	Name  string
	Value string
}

// buildSubmissionViews decrypts the stored evidence fields and groups them back
// into submissions (rows of one submission share the result ID + timestamp).
// A value that no longer decrypts (key rotated since capture) is shown as an
// unreadable marker rather than failing the whole page.
func buildSubmissionViews(rows []store.SubmissionRow, encKey []byte) []submissionView {
	var out []submissionView
	index := map[string]int{}
	for _, row := range rows {
		key := row.ResultID + "|" + row.CreatedAt.Format(time.RFC3339Nano)
		i, ok := index[key]
		if !ok {
			out = append(out, submissionView{Email: row.Email, At: row.CreatedAt})
			i = len(out) - 1
			index[key] = i
		}
		val := "(oxunmur)"
		if b, err := auth.Decrypt(encKey, row.ValueEnc); err == nil {
			val = string(b)
		}
		out[i].Fields = append(out[i].Fields, submissionFieldView{Name: row.Field, Value: val})
	}
	return out
}
