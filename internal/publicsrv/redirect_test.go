package publicsrv

import (
	"testing"
)

func TestExpandRedirectURL(t *testing.T) {
	baseCalled := 0
	baseFor := func() string {
		baseCalled++
		return "https://xyz.trycloudflare.com"
	}

	// No placeholders: the URL must pass through byte-identical (existing
	// public campaigns keep their exact behaviour) and no base lookup happens.
	in := "https://vps.example/form"
	if got := expandRedirectURL(in, "tok123", baseFor); got != in {
		t.Errorf("plain URL changed: %q", got)
	}
	if baseCalled != 0 {
		t.Error("baseFor must not be called without a BaseURL placeholder")
	}

	got := expandRedirectURL("https://vps.example/form?tok={{.Token}}&gw={{.BaseURL}}", "tok123", baseFor)
	want := "https://vps.example/form?tok=tok123&gw=https%3A%2F%2Fxyz.trycloudflare.com"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if baseCalled != 1 {
		t.Errorf("baseFor called %d times, want 1", baseCalled)
	}

	// A token with URL-special characters must be escaped.
	got = expandRedirectURL("https://vps.example/f?t={{.Token}}", "a b&c", baseFor)
	if got != "https://vps.example/f?t=a+b%26c" {
		t.Errorf("token not escaped: %q", got)
	}
}
