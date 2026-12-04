package publicsrv

import (
	"strings"
	"testing"
)

// TestFilterSubmissionFieldsDropsSecrets locks in the privacy rule: password
// and other secret-bearing fields must be dropped by NAME before any storage,
// while ordinary evidence fields (name/surname/email) survive.
func TestFilterSubmissionFieldsDropsSecrets(t *testing.T) {
	form := map[string][]string{
		"username":      {"  eli@acme.az "},
		"first_name":    {"Eli"},
		"last_name":     {"Əliyev"},
		"password":      {"s3cret"},
		"Passwd2":       {"s3cret"},
		"Yeni_parol":    {"yeni"},
		"Пароль":        {"пароль"},
		"otp_code":      {"123456"},
		"card_cvv":      {"123"},
		"empty_field":   {""},
		"blank_field":   {"   "},
		"comment":       {"Salam"},
		"second_choice": {"a", "b"}, // only the first value is kept
	}
	out := filterSubmissionFields(form)
	got := map[string]string{}
	for _, f := range out {
		got[f.Name] = f.Value
	}
	for _, forbidden := range []string{"password", "Passwd2", "Yeni_parol", "Пароль", "otp_code", "card_cvv", "empty_field", "blank_field"} {
		if _, ok := got[forbidden]; ok {
			t.Errorf("field %q must not be captured", forbidden)
		}
	}
	if got["username"] != "eli@acme.az" || got["first_name"] != "Eli" || got["last_name"] != "Əliyev" || got["comment"] != "Salam" {
		t.Errorf("evidence fields wrong: %+v", got)
	}
	if got["second_choice"] != "a" {
		t.Errorf("only the first value must be kept, got %q", got["second_choice"])
	}
	if len(out) != 5 {
		t.Errorf("got %d fields, want 5: %+v", len(out), out)
	}
}

func TestFilterSubmissionFieldsCapsLengthAndCount(t *testing.T) {
	form := map[string][]string{"note": {strings.Repeat("a", 300)}}
	out := filterSubmissionFields(form)
	if len(out) != 1 || !strings.HasSuffix(out[0].Value, "…") {
		t.Fatalf("long value must be truncated with ellipsis: %+v", out)
	}
	if n := len([]rune(out[0].Value)); n != 201 {
		t.Errorf("got %d runes, want 200 + ellipsis", n)
	}

	many := map[string][]string{}
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v"} {
		many[k] = []string{"x"}
	}
	if out := filterSubmissionFields(many); len(out) > 20 {
		t.Errorf("field count must be capped at 20, got %d", len(out))
	}
}

func TestIsSecretField(t *testing.T) {
	secret := []string{"password", "Password", "old-password", "passwd", "pwd", "parol", "YENI_PAROL", "пароль", "user_otp", "pin_code", "cvv2", "cvc"}
	for _, n := range secret {
		if !isSecretField(n) {
			t.Errorf("%q must be secret", n)
		}
	}
	plain := []string{"username", "email", "first_name", "last_name", "comment", "department"}
	for _, n := range plain {
		if isSecretField(n) {
			t.Errorf("%q must not be secret", n)
		}
	}
}
