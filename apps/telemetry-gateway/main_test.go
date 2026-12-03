package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testServer() *server {
	return newServer(slog.New(slog.NewJSONHandler(io.Discard, nil)), faults{})
}

func post(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b)))
	return rr
}

func TestValidate(t *testing.T) {
	ok := Frame{SatID: "sat-1", BatteryV: 28, TempC: 20, Mode: "NOMINAL"}
	if err := validate(ok); err != nil {
		t.Fatalf("expected valid frame, got %v", err)
	}
	bad := []Frame{
		{BatteryV: 28, Mode: "NOMINAL"},
		{SatID: "s", BatteryV: 99, Mode: "NOMINAL"},
		{SatID: "s", BatteryV: 28, TempC: 500, Mode: "NOMINAL"},
		{SatID: "s", BatteryV: 28, Mode: "PARTY"},
	}
	for i, f := range bad {
		if validate(f) == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestTelemetryAcceptedAndStored(t *testing.T) {
	s := testServer()
	h := s.routes()
	rr := post(t, h, "/v1/telemetry", Frame{SatID: "sat-1", Seq: 1, TS: time.Now(), BatteryV: 27.5, TempC: 12, Mode: "NOMINAL"})
	if rr.Code != http.StatusAccepted {
		t.Fatalf("want 202, got %d", rr.Code)
	}
	if _, ok := s.sats["sat-1"]; !ok {
		t.Fatal("frame not stored")
	}
}

func TestTelemetryRejectsMalformed(t *testing.T) {
	h := testServer().routes()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/v1/telemetry", bytes.NewBufferString("{not json")))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rr.Code)
	}
}

func TestCommandPassWindow(t *testing.T) {
	s := testServer()
	h := s.routes()
	// find one minute where the pass is open and one where it is closed
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var open, closed time.Time
	for m := 0; m < 10; m++ {
		ts := base.Add(time.Duration(m) * time.Minute)
		if passOpen("sat-1", ts) {
			open = ts
		} else {
			closed = ts
		}
	}
	s.now = func() time.Time { return open }
	if rr := post(t, h, "/v1/commands", Command{SatID: "sat-1", Cmd: "PING"}); rr.Code != http.StatusAccepted {
		t.Fatalf("pass open: want 202, got %d", rr.Code)
	}
	s.now = func() time.Time { return closed }
	if rr := post(t, h, "/v1/commands", Command{SatID: "sat-1", Cmd: "PING"}); rr.Code != http.StatusConflict {
		t.Fatalf("pass closed: want 409, got %d", rr.Code)
	}
}

func TestReadinessFlipsOnShutdown(t *testing.T) {
	s := testServer()
	h := s.routes()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("want ready")
	}
	s.ready.Store(false)
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503 while draining")
	}
}
