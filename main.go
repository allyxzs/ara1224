package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func show(res map[string]interface{}, title string) {
	m := res["metrics"].(map[string]float64)
	fmt.Println(title)
	fmt.Printf("Routes: %.0f · Total km: %.2f · Hours: %.2f · Capacity use: %.2f%%\n",
		m["routes"], m["total_km"], m["total_hours"], m["utilization_pct"])
	fmt.Printf("Fuel: %.2f · Labor: %.2f · Fixed: %.2f · Total: %.2f · Per delivery: %.2f\n",
		m["fuel_cost"], m["labor_cost"], m["fixed_cost"], m["total_cost"], m["cost_per_delivery"])
	for _, s := range res["items"].([]Scenario) {
		fmt.Printf("  %-16s total %.2f · per delivery %.2f · routes %.0f · hours %.2f\n",
			s.Name, s.TotalCost, s.CostPerDelivery, s.Routes, s.TotalHours)
	}
	fmt.Println("Recommendations:", strings.Join(res["notes"].([]string), ", "))
}

func main() {
	var args []string
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "--lang") {
			args = append(args, a)
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1224 1.0.0")
	case "demo":
		res, _ := Simulate(Demo)
		show(res, "ARA 1224 Delivery Simulator — demo (fictional scenario) (2026-12-17)")
	case "simulate":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1224 simulate <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Simulate(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(res, "ARA 1224 Delivery Simulator — simulation")
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(Grafico()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(Grafico())
		}
	case "serve":
		fmt.Printf("ARA 1224 at http://127.0.0.1:%d\n", Porta)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
