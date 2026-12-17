package main

import (
	"strings"
	"testing"
)

func TestDemoMath(t *testing.T) {
	res, err := Simulate(Demo)
	if err != nil {
		t.Fatal(err)
	}
	m := res["metrics"].(map[string]float64)
	if m["routes"] != 4 || m["total_km"] != 720 {
		t.Fatalf("routes/km: %v", m)
	}
	if m["fixed_cost"] != 720 || m["fuel_cost"] != 464 {
		t.Fatalf("costs: %v", m)
	}
	if m["total_cost"] != m["fuel_cost"]+m["labor_cost"]+m["fixed_cost"] {
		// allow rounding of components
		if diff := m["total_cost"] - (m["fuel_cost"] + m["labor_cost"] + m["fixed_cost"]); diff > 0.02 || diff < -0.02 {
			t.Fatalf("total mismatch: %v", m)
		}
	}
	if m["cost_per_delivery"] <= 0 || m["utilization_pct"] <= 0 {
		t.Fatalf("per delivery/utilization: %v", m)
	}
}

func TestScenarios(t *testing.T) {
	res, _ := Simulate(Demo)
	items := res["items"].([]Scenario)
	if len(items) != 5 || items[0].Name != "base" {
		t.Fatalf("items: %+v", items)
	}
	names := map[string]bool{}
	for _, s := range items {
		names[s.Name] = true
	}
	for _, want := range []string{"plus_vehicle", "minus_vehicle", "larger_capacity", "slower_traffic"} {
		if !names[want] {
			t.Fatalf("missing %s", want)
		}
	}
	// slower traffic must not be cheaper than base
	for _, s := range items {
		if s.Name == "slower_traffic" && s.TotalCost < items[0].TotalCost {
			t.Fatalf("slow cheaper: %+v", s)
		}
	}
}

func TestValidation(t *testing.T) {
	bad := Demo
	bad.Deliveries = 0
	if _, err := Simulate(bad); err == nil {
		t.Fatal("expected error")
	}
	bad = Demo
	bad.SpeedKmh = -1
	if _, err := Simulate(bad); err == nil {
		t.Fatal("expected error")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if Grafico() != Grafico() || !strings.Contains(Grafico(), "<svg") {
		t.Fatal("grafico")
	}
}
