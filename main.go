package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1436 1.0.0")
	case "demo":
		fmt.Println("ARA 1436 — Black Hole Visualizer (demo, 2026-12-18)")
		for _, o := range DemoObjects() {
			fmt.Printf("- %-20s mass %.4g Msun  Rs %.4g km  photon %.4g km  ISCO %.4g km  T %.3g K  dilation@3Rs %.3f\n",
				o.Name, o.MassSolar, o.SchwarzschildKm, o.PhotonSphereKm, o.ISCOKm, o.HawkingK, o.TimeDilation)
		}
		fmt.Println("3 objects · Schwarzschild model · ISCO at 3 Rs")
	case "calc":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1436 calc FILE")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in struct {
			Objects []struct {
				Name       string  `json:"name"`
				MassSolar  float64 `json:"mass_solar"`
				DistanceRs float64 `json:"distance_rs"`
			} `json:"objects"`
		}
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out := []BlackHole{}
		for _, o := range in.Objects {
			d := o.DistanceRs
			if d == 0 {
				d = 3
			}
			bh, err := Calc(o.Name, o.MassSolar, d)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			out = append(out, bh)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"objects": out})
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1436 [demo|calc FILE|grafico [OUT]|serve|--version]")
		os.Exit(2)
	}
}
