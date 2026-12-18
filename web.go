package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 14360

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]any{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1436", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, Demo()) })
	mux.HandleFunc("/api/blackhole", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var in struct {
			Name       string  `json:"name"`
			MassSolar  float64 `json:"mass_solar"`
			DistanceRs float64 `json:"distance_rs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		if in.DistanceRs == 0 {
			in.DistanceRs = 3
		}
		bh, err := Calc(in.Name, in.MassSolar, in.DistanceRs)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"result": bh, "summary": map[string]any{
			"schwarzschild_km": bh.SchwarzschildKm, "isco_km": bh.ISCOKm,
			"time_dilation_factor": bh.TimeDilation, "hawking_temperature_k": bh.HawkingK}})
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1436 on http://127.0.0.1:%d\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
}
