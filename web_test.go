package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoPost(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	if health["agente"] != "ara1436" || health["porta"] != float64(14360) {
		t.Fatalf("health=%v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	if resp.StatusCode != 200 {
		t.Fatal(resp.Status)
	}
	resp, _ = http.Post(srv.URL+"/api/blackhole", "application/json", strings.NewReader(`{"mass_solar":10,"distance_rs":3}`))
	if resp.StatusCode != 200 {
		t.Fatal(resp.Status)
	}
	var out struct {
		Summary map[string]any `json:"summary"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out.Summary["schwarzschild_km"] == nil {
		t.Fatal("summary")
	}
}
