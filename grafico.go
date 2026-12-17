package main

import "fmt"

func Grafico() string {
	res, _ := Simulate(Demo)
	m := res["metrics"].(map[string]float64)
	parts := []struct {
		label string
		value float64
		color string
	}{{"fuel", m["fuel_cost"], "#eab308"}, {"labor", m["labor_cost"], "#facc15"}, {"fixed", m["fixed_cost"], "#a16207"}}
	max := 0.0
	for _, p := range parts {
		if p.value > max {
			max = p.value
		}
	}
	bars := ""
	for i, p := range parts {
		w := int(500 * p.value / max)
		y := 70 + i*64
		bars += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#e2e8f0\" font-family=\"sans-serif\" font-size=\"17\">%s</text><rect x=\"120\" y=\"%d\" width=\"%d\" height=\"34\" rx=\"9\" fill=\"%s\"/><text x=\"%d\" y=\"%d\" fill=\"#f4f6fb\" font-family=\"sans-serif\" font-size=\"17\">%.2f</text>",
			y+24, p.label, y, w, p.color, 132+w, y+24, p.value)
	}
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 820 300\"><rect width=\"820\" height=\"300\" rx=\"24\" fill=\"#0b0f17\"/>" +
		"<text x=\"30\" y=\"42\" fill=\"#facc15\" font-family=\"sans-serif\" font-size=\"22\" font-weight=\"700\">ARA 1224 · cost breakdown (demo)</text>" + bars + "</svg>\n"
}
