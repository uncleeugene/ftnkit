package mailer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequests(t *testing.T) {
	var got map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/status":
			w.Write([]byte(`{"address":"2:9999/1","version":"0.8","outbound_queue":[{"address":"2:9999/2","files":3}]}`))
		case "/api/control":
			json.NewDecoder(r.Body).Decode(&got)
			if got["action"] == "call_now" && got["address"] == "" {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"message":"no address"}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ctx := context.Background()

	c := New(srv.URL, "tok")
	s, err := c.Status(ctx)
	if err != nil || s.Address != "2:9999/1" || len(s.Queue) != 1 || s.Queue[0].Files != 3 {
		t.Fatalf("status: %+v %v", s, err)
	}
	if err := c.Poll(ctx, "2:9999/2", "crash"); err != nil || got["action"] != "queue_poll" || got["flavor"] != "crash" {
		t.Errorf("poll: %v %v", got, err)
	}
	var e *Error
	if err := c.Call(ctx, ""); !errors.As(err, &e) || e.Code != 400 || e.Message != "no address" {
		t.Errorf("call: %v", err)
	}
	if _, err := New(srv.URL, "wrong").Status(ctx); !errors.As(err, &e) || e.Code != 401 {
		t.Errorf("token: %v", err)
	}
	srv.Close()
	if _, err := c.Status(ctx); !errors.As(err, &e) || e.Cause == nil {
		t.Errorf("down: %v", err)
	}
}
