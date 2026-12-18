package main

import (
	"errors"
	"math"
)

const (
	G       = 6.67430e-11
	Msun    = 1.98847e30
	Clight  = 299792458.0
	Hbar    = 1.054571817e-34
	KBoltz  = 1.380649e-23
)

type BlackHole struct {
	Name            string  `json:"name"`
	MassSolar       float64 `json:"mass_solar"`
	DistanceRs      float64 `json:"distance_rs"`
	SchwarzschildKm float64 `json:"schwarzschild_km"`
	PhotonSphereKm  float64 `json:"photon_sphere_km"`
	ISCOKm          float64 `json:"isco_km"`
	HawkingK        float64 `json:"hawking_temperature_k"`
	EscapeFractionC float64 `json:"escape_velocity_fraction_c"`
	TimeDilation    float64 `json:"time_dilation_factor"`
	MeanDensity     float64 `json:"mean_density_kg_m3"`
}

func Calc(name string, massSolar, distanceRs float64) (BlackHole, error) {
	if massSolar <= 0 || math.IsNaN(massSolar) || math.IsInf(massSolar, 0) {
		return BlackHole{}, errors.New("mass_solar must be positive")
	}
	if distanceRs <= 1 {
		return BlackHole{}, errors.New("distance_rs must be greater than 1 (outside the horizon)")
	}
	mass := massSolar * Msun
	rs := 2 * G * mass / (Clight * Clight) // metres
	if name == "" {
		name = "custom"
	}
	return BlackHole{
		Name: name, MassSolar: massSolar, DistanceRs: distanceRs,
		SchwarzschildKm: rs / 1000, PhotonSphereKm: 1.5 * rs / 1000, ISCOKm: 3 * rs / 1000,
		HawkingK:        Hbar * math.Pow(Clight, 3) / (8 * math.Pi * G * mass * KBoltz),
		EscapeFractionC: 1 / math.Sqrt(distanceRs),
		TimeDilation:    math.Sqrt(1 - 1/distanceRs),
		MeanDensity:     mass / (4.0 / 3.0 * math.Pi * math.Pow(rs, 3)),
	}, nil
}

func DemoObjects() []BlackHole {
	specs := []struct {
		name string
		mass float64
	}{{"stellar black hole", 10}, {"Sagittarius A*", 4.3e6}, {"M87*", 6.5e9}}
	out := make([]BlackHole, 0, len(specs))
	for _, s := range specs {
		bh, _ := Calc(s.name, s.mass, 3)
		out = append(out, bh)
	}
	return out
}

func Demo() map[string]any {
	objs := DemoObjects()
	return map[string]any{
		"agent": "ara1436", "reference_date": "2026-12-18", "objects": objs,
		"summary": map[string]any{"objects": len(objs), "model": "Schwarzschild",
			"sgr_a_rs_km": objs[1].SchwarzschildKm, "isco_rs": 3},
	}
}
