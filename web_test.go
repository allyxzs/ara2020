package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{"/api/health": `"agente":"ara2020"`, "/api/demo": `"agent":"ara2020"`, "/": "ARA 2020"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) { t.Fatalf("%s %d %s", path, rec.Code, rec.Body.String()) }
	}
}
func TestPost(t *testing.T) {
	body := `{"items":[{"name":"x","area_m2":1,"robot_rate_m2_day":1,"hazard_pct":1,"supervision_pct":1}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != http.StatusOK { t.Fatalf("post %d %s", rec.Code, rec.Body.String()) }
}
