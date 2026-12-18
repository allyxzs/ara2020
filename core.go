package main

import (
	"fmt"
	"math"
	"strings"
)

const Agent = "ara2020"
const Port = 20200
const Version = "1.0.0"
const Date = "2026-12-18"

type Field struct {
	Key string
	Max, Weight float64
	Sign int
}

var Fields = []Field{
	{"area_m2", 2000.0, 20.0, 1},
	{"robot_rate_m2_day", 300.0, 35.0, 1},
	{"hazard_pct", 100.0, 25.0, -1},
	{"supervision_pct", 100.0, 20.0, 1},
}
var DCoef = []float64{0.0, 0.045, 0.12, 0.0, 0.0, 0.0} // base, a, b, c, d, a*b

type DemoItem struct {
	Name string
	Vals []float64
}

var DemoItems = []DemoItem{
	{"Bricklaying arm, block A", []float64{850.0, 220.0, 45.0, 90.0}},
	{"Rebar tying crawler", []float64{640.0, 180.0, 55.0, 85.0}},
	{"Site scanning drone", []float64{1900.0, 300.0, 20.0, 95.0}},
	{"Material hauling AGV", []float64{1200.0, 260.0, 38.0, 88.0}},
	{"Facade inspection climber", []float64{420.0, 90.0, 72.0, 100.0}},
}

type Row struct {
	Name string `json:"name"`
	Score float64 `json:"score"`
	Level string `json:"level"`
	Derived float64 `json:"derived"`
	Flags []string `json:"flags"`
}
type Summary struct {
	Count int `json:"count"`
	Average float64 `json:"average"`
	Best string `json:"best"`
	Caution int `json:"caution"`
	TotalDerived float64 `json:"total_derived"`
}
type Result struct {
	Agent string `json:"agent"`
	Date string `json:"date"`
	Items []Row `json:"items"`
	Summary Summary `json:"summary"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func level(s float64) string {
	if s >= 75 { return "strong" }
	if s >= 55 { return "steady" }
	return "review"
}

func Analyze(items []map[string]any) (Result, error) {
	if len(items) == 0 { return Result{}, fmt.Errorf("items must be a non-empty list") }
	rows := []Row{}
	for _, it := range items {
		name, ok := it["name"].(string)
		if !ok || strings.TrimSpace(name) == "" { return Result{}, fmt.Errorf("item name is required") }
		vals := make([]float64, 4)
		score := 0.0
		flags := []string{}
		for i, f := range Fields {
			v, ok := it[f.Key].(float64)
			if !ok || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
				return Result{}, fmt.Errorf("field %s must be a finite number >= 0", f.Key)
			}
			vals[i] = v
			r := math.Min(v/f.Max, 1)
			if f.Sign > 0 { score += f.Weight * r } else { score += f.Weight * (1 - r) }
			if f.Sign < 0 && v > 0.75*f.Max { flags = append(flags, "watch:"+f.Key) }
		}
		score = round1(score)
		if score < 45 { flags = append(flags, "review") }
		if score >= 80 { flags = append(flags, "strong") }
		derived := round1(DCoef[0] + DCoef[1]*vals[0] + DCoef[2]*vals[1] + DCoef[3]*vals[2] + DCoef[4]*vals[3] + DCoef[5]*vals[0]*vals[1])
		rows = append(rows, Row{name, score, level(score), derived, flags})
	}
	best := rows[0]; sum := 0.0; total := 0.0; caution := 0
	for _, r := range rows {
		if r.Score > best.Score { best = r }
		sum += r.Score; total += r.Derived
		if r.Score < 55 || len(r.Flags) > 0 { caution++ }
	}
	return Result{Agent, Date, rows, Summary{len(rows), round1(sum / float64(len(rows))), best.Name, caution, round1(total)}}, nil
}

func Demo() Result {
	items := []map[string]any{}
	for _, d := range DemoItems {
		m := map[string]any{"name": d.Name}
		for i, f := range Fields { m[f.Key] = d.Vals[i] }
		items = append(items, m)
	}
	r, _ := Analyze(items)
	return r
}
