package utils

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestRespondWithJson(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/test", nil)
    res := httptest.NewRecorder()

    want := map[string]string{"message": "ok"}

    RespondWithJson(req, res, want)

    if res.Code != http.StatusOK {
        t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
    }

    if got := res.Header().Get("Content-Type"); got != "application/json" {
        t.Fatalf("expected application/json, got %q", got)
    }

    var body map[string]string
    if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
        t.Fatalf("could not decode response: %v", err)
    }

    if body["message"] != want["message"] {
        t.Errorf("expected %q, got %q", want["message"], body["message"])
    }
}

func TestRespondWithHTTPMessage(t *testing.T) {
    req := httptest.NewRequest(http.MethodPost, "/test", nil)
    res := httptest.NewRecorder()

    const status = http.StatusBadRequest
    const message = "invalid request"

    RespondWithHTTPMessage(req, res, status, message)

    if res.Code != status {
        t.Fatalf("expected status %d, got %d", status, res.Code)
    }

    if got := res.Header().Get("Content-Type"); got != "application/json" {
        t.Fatalf("expected application/json, got %q", got)
    }

    var body HTTPMessage
    if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
        t.Fatalf("could not decode response: %v", err)
    }

    if body.StatusCode != status {
        t.Errorf("expected status_code %d, got %d", status, body.StatusCode)
    }

    if body.Message != message {
        t.Errorf("expected message %q, got %q", message, body.Message)
    }
}
