package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestHealthDemoSimulate(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara1224" || health["porta"] != float64(12240) {
		t.Fatalf("health: %v", health)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "total_cost") {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
	body := `{"deliveries":120,"vehicles":4,"avg_km":6,"vehicle_capacity":35,"fuel_price_per_liter":5.8,"km_per_liter":9,"driver_hour_cost":28,"speed_kmh":32,"service_min":6,"fixed_vehicle_cost":180}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("simulate: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader(`{"deliveries":0}`)))
	if rec.Code != 400 {
		t.Fatalf("bad simulate should 400, got %d", rec.Code)
	}
}

func TestPageTrilingual(t *testing.T) {
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `||"en"`} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(i18nJSON), &dict); err != nil {
		t.Fatal(err)
	}
	if len(dict) != 3 {
		t.Fatalf("langs: %v", dict)
	}
	keys := func(lang string) []string {
		var ks []string
		for k := range dict[lang] {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return ks
	}
	base := strings.Join(keys("en"), ",")
	if len(keys("en")) < 25 {
		t.Fatal("too few keys")
	}
	for _, lang := range []string{"pt", "es"} {
		if strings.Join(keys(lang), ",") != base {
			t.Fatalf("keys differ for %s", lang)
		}
	}
}

func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
