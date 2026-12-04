package vpspoll

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchParsesEventsAndSendsAuth(t *testing.T) {
	var gotPath, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.RequestURI()
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"events":[
			{"id":1,"type":"click","token":"tok1","ip":"10.0.0.1","ua":"UA1"},
			{"id":2,"type":"submit","token":"tok1","ip":"10.0.0.1","fields":{"firstName":"Eli","email":"e@x.az"}}
		]}`))
	}))
	defer srv.Close()

	p := New(nil, nil, time.Second)
	events, err := p.fetch(context.Background(), srv.URL, "secret", 41)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/events?after=41" {
		t.Errorf("path = %q", gotPath)
	}
	if gotAuth != "Bearer secret" {
		t.Errorf("auth header = %q", gotAuth)
	}
	if len(events) != 2 || events[0].Type != "click" || events[1].Fields["firstName"] != "Eli" {
		t.Errorf("unexpected events: %+v", events)
	}
}

func TestFetchRejectsNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	p := New(nil, nil, time.Second)
	if _, err := p.fetch(context.Background(), srv.URL, "bad", 0); err == nil {
		t.Error("403 must be an error")
	}
}
