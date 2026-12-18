package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestSchwarzschild(t *testing.T) {
	bh, err := Calc("x", 10, 3)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(bh.SchwarzschildKm-29.53) > 0.1 {
		t.Fatalf("Rs=%v", bh.SchwarzschildKm)
	}
	if math.Abs(bh.ISCOKm-3*bh.SchwarzschildKm) > 1e-9 || math.Abs(bh.PhotonSphereKm-1.5*bh.SchwarzschildKm) > 1e-9 {
		t.Fatal("photon/ISCO")
	}
	if math.Abs(bh.TimeDilation-math.Sqrt(2.0/3.0)) > 1e-12 {
		t.Fatalf("dilation=%v", bh.TimeDilation)
	}
}
func TestHawkingAndInvalid(t *testing.T) {
	bh, _ := Calc("x", 1, 2)
	if math.Abs(bh.HawkingK-6.17e-8) > 0.1e-8 {
		t.Fatalf("T=%v", bh.HawkingK)
	}
	if _, err := Calc("x", 0, 3); err == nil {
		t.Fatal("mass 0")
	}
	if _, err := Calc("x", 10, 1); err == nil {
		t.Fatal("inside horizon")
	}
}
func TestDemoGrafico(t *testing.T) {
	if len(DemoObjects()) != 3 || GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "M87") {
		t.Fatal("demo/grafico")
	}
}
func TestTrilingual(t *testing.T) {
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1436-lang"} {
		if !strings.Contains(pagina, token) {
			t.Fatalf("missing %s", token)
		}
	}
	for _, key := range []string{"subtitle", "mass", "distance", "run", "demo", "results", "privacy", "limits", "hint"} {
		if c := strings.Count(pagina, `"`+key+`":`); c != 3 {
			t.Fatalf("key %s count %d", key, c)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing link %s", f, other)
			}
		}
	}
}
