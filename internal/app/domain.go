package app

import (
	"fmt"
	"math/rand"
)

const ProjectSlug = "capacity-oracle"
const ProjectName = "Capacity Oracle"
const ProjectTagline = "Forecast the day your headroom disappears"
const ProjectDescription = "Combine current utilisation and growth to estimate days-to-limit, then scale before the pager fires."
const ResourceName = "Capacity"

var Actions = []Action{
	{Key: "forecast", Label: "Forecast"},
	{Key: "scale", Label: "Scale"},
	{Key: "reset", Label: "Reset"},
}

func Seed() []Item {
	return []Item{
		{Name: "checkout cpu", Owner: "payments", Fields: map[string]any{"current": 62, "growthPct": 3.2, "headroomPct": 38}},
		{Name: "search memory", Owner: "discovery", Fields: map[string]any{"current": 78, "growthPct": 5.1, "headroomPct": 22}},
		{Name: "ledger disk", Owner: "data", Fields: map[string]any{"current": 45, "growthPct": 1.4, "headroomPct": 55}},
	}
}

func Defaults(it *Item) {
	if Num(it, "current") == 0 {
		SetNum(it, "current", 50)
	}
	if Num(it, "growthPct") == 0 {
		SetNum(it, "growthPct", 2)
	}
	if Num(it, "headroomPct") == 0 {
		SetNum(it, "headroomPct", 50)
	}
}

func Evaluate(it *Item) error {
	current := Clamp(Num(it, "current"), 0, 100)
	growth := Num(it, "growthPct")
	headroom := Num(it, "headroomPct")
	if growth <= 0 {
		growth = 0.1
		SetNum(it, "growthPct", growth)
	}
	days := headroom / growth * 30
	SetNum(it, "daysToLimit", Round(days, 1))
	it.Score = Round(days, 1)
	switch {
	case days < 15:
		it.Status = "CRITICAL"
	case days < 45:
		it.Status = "WATCH"
	default:
		it.Status = "HEALTHY"
	}
	SetNum(it, "current", current)
	return nil
}

func Act(it *Item, action string) (string, error) {
	switch action {
	case "forecast":
		return "forecast refreshed", nil
	case "scale":
		SetNum(it, "current", Clamp(Num(it, "current")*0.8, 0, 100))
		SetNum(it, "headroomPct", Clamp(Num(it, "headroomPct")+20, 0, 100))
		return "capacity scaled by 25%", nil
	case "reset":
		SetNum(it, "current", 50)
		SetNum(it, "headroomPct", 50)
		return "capacity reset", nil
	}
	return "", fmt.Errorf("unknown action %q", action)
}

func Simulate(it *Item) {
	SetNum(it, "growthPct", Clamp(Num(it, "growthPct")+(rand.Float64()-0.5), 0.1, 20))
	SetNum(it, "current", Clamp(Num(it, "current")+rand.Float64()*3, 0, 100))
	SetNum(it, "headroomPct", Clamp(100-Num(it, "current"), 0, 100))
}

func Summary(items []Item) map[string]any {
	out := map[string]any{"total": len(items)}
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Status]++
	}
	for k, v := range counts {
		out[k] = v
	}
	return out
}
