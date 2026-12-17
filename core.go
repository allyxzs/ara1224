package main

import (
	"fmt"
	"math"
)

type Input struct {
	Deliveries        float64 `json:"deliveries"`
	Vehicles          float64 `json:"vehicles"`
	AvgKm             float64 `json:"avg_km"`
	VehicleCapacity   float64 `json:"vehicle_capacity"`
	FuelPricePerLiter float64 `json:"fuel_price_per_liter"`
	KmPerLiter        float64 `json:"km_per_liter"`
	DriverHourCost    float64 `json:"driver_hour_cost"`
	SpeedKmh          float64 `json:"speed_kmh"`
	ServiceMin        float64 `json:"service_min"`
	FixedVehicleCost  float64 `json:"fixed_vehicle_cost"`
}

var Demo = Input{Deliveries: 120, Vehicles: 4, AvgKm: 6, VehicleCapacity: 35,
	FuelPricePerLiter: 5.8, KmPerLiter: 9, DriverHourCost: 28, SpeedKmh: 32,
	ServiceMin: 6, FixedVehicleCost: 180}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

type Scenario struct {
	Name            string  `json:"name"`
	TotalCost       float64 `json:"total_cost"`
	CostPerDelivery float64 `json:"cost_per_delivery"`
	Routes          float64 `json:"routes"`
	TotalHours      float64 `json:"total_hours"`
}

func compute(in Input) (Scenario, map[string]float64) {
	routes := math.Ceil(in.Deliveries / in.VehicleCapacity)
	if routes < in.Vehicles {
		routes = in.Vehicles
	}
	totalKm := in.Deliveries * in.AvgKm
	hours := totalKm/in.SpeedKmh + in.Deliveries*in.ServiceMin/60
	fuel := totalKm / in.KmPerLiter * in.FuelPricePerLiter
	labor := hours * in.DriverHourCost
	fixed := in.Vehicles * in.FixedVehicleCost
	total := fuel + labor + fixed
	return Scenario{TotalCost: r2(total), CostPerDelivery: r2(total / in.Deliveries),
			Routes: routes, TotalHours: r2(hours)},
		map[string]float64{"routes": routes, "total_km": r2(totalKm), "total_hours": r2(hours),
			"fuel_cost": r2(fuel), "labor_cost": r2(labor), "fixed_cost": r2(fixed),
			"total_cost": r2(total), "cost_per_delivery": r2(total / in.Deliveries),
			"deliveries_per_route": r2(in.Deliveries / routes),
			"utilization_pct":      r2(100 * in.Deliveries / (routes * in.VehicleCapacity))}
}

func Simulate(in Input) (map[string]interface{}, error) {
	for name, v := range map[string]float64{"deliveries": in.Deliveries, "vehicles": in.Vehicles,
		"avg_km": in.AvgKm, "vehicle_capacity": in.VehicleCapacity, "km_per_liter": in.KmPerLiter,
		"speed_kmh": in.SpeedKmh} {
		if v <= 0 || math.IsNaN(v) {
			return nil, fmt.Errorf("invalid %s", name)
		}
	}
	if in.FuelPricePerLiter < 0 || in.DriverHourCost < 0 || in.ServiceMin < 0 || in.FixedVehicleCost < 0 {
		return nil, fmt.Errorf("costs must be >= 0")
	}
	base, metrics := compute(in)
	base.Name = "base"
	items := []Scenario{base}
	plus := in
	plus.Vehicles++
	s, _ := compute(plus)
	s.Name = "plus_vehicle"
	items = append(items, s)
	if in.Vehicles > 1 {
		minus := in
		minus.Vehicles--
		s, _ = compute(minus)
		s.Name = "minus_vehicle"
		items = append(items, s)
	}
	bigger := in
	bigger.VehicleCapacity = math.Ceil(in.VehicleCapacity * 1.25)
	s, _ = compute(bigger)
	s.Name = "larger_capacity"
	items = append(items, s)
	slow := in
	slow.SpeedKmh *= 0.8
	s, _ = compute(slow)
	s.Name = "slower_traffic"
	items = append(items, s)
	notes := []string{"rec_vehicle", "rec_traffic"}
	if metrics["utilization_pct"] < 70 {
		notes = append(notes, "rec_capacity")
	}
	return map[string]interface{}{"ok": true, "metrics": metrics, "items": items, "notes": notes}, nil
}
