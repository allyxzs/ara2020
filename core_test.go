package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	d := Demo()
	if d.Agent != "ara2020" || d.Summary.Count != 5 { t.Fatalf("bad demo %+v", d.Summary) }
	for _, r := range d.Items { if r.Score < 0 || r.Score > 100 { t.Fatalf("score out of range %v", r) } }
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(nil); err == nil { t.Fatal("empty should fail") }
	bad := map[string]any{"name": "x"}
	for _, f := range Fields { bad[f.Key] = -1.0 }
	if _, err := Analyze([]map[string]any{bad}); err == nil { t.Fatal("negative should fail") }
	if _, err := Analyze([]map[string]any{{"name": "x"}}); err == nil { t.Fatal("missing fields should fail") }
}
func TestGraficoDeterministic(t *testing.T) {
	if Grafico() != Grafico() { t.Fatal("grafico not deterministic") }
	b, err := os.ReadFile("assets/grafico.svg")
	if err != nil || string(b) != Grafico() { t.Fatal("grafico asset mismatch") }
}
func TestI18nSameKeys(t *testing.T) {
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});const DEMO`).FindStringSubmatch(Page)
	if m == nil { t.Fatal("i18n not found") }
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil { t.Fatal(err) }
	if len(d) != 3 { t.Fatalf("langs %d", len(d)) }
	for k := range d["en"] {
		if _, ok := d["pt"][k]; !ok { t.Fatalf("pt missing %s", k) }
		if _, ok := d["es"][k]; !ok { t.Fatalf("es missing %s", k) }
	}
	if len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) { t.Fatal("key counts differ") }
	if !strings.Contains(Page, "localStorage") || !strings.Contains(Page, `data-lang="pt"`) { t.Fatal("selector/storage missing") }
}
func TestReadmesAndAssets(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "demo.gif") { t.Fatalf("readme %s", f) }
	}
	for _, f := range []string{"assets/logo.svg", "assets/print.png", "assets/demo.gif", "assets/grafico.svg"} {
		st, err := os.Stat(f)
		if err != nil || st.Size() < 100 { t.Fatalf("asset %s", f) }
	}
}
