package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReady(t *testing.T) {
	response := httptest.NewRecorder()
	ready(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	var result struct {
		Ready  bool   `json:"ready"`
		Marker string `json:"marker"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || !result.Ready || result.Marker != releaseMarker || response.Code != http.StatusOK {
		t.Fatal("invalid readiness response")
	}
}

func TestRejectPost(t *testing.T) {
	response := httptest.NewRecorder()
	ready(response, httptest.NewRequest(http.MethodPost, "/readyz", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatal("expected read-only handler")
	}
}
