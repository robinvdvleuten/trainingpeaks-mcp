package api

import "testing"

func f64(v float64) *float64 { return &v }
func strp(v string) *string  { return &v }

func TestDistanceKm(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		distance *float64
		units    *string
		want     *float64
	}{
		{"nil distance", nil, strp("Meters"), nil},
		{"meters lowercase", f64(42195), strp("meters"), f64(42.195)},
		{"meters capitalized", f64(100000), strp("Meters"), f64(100)},
		{"metres spelling", f64(5000), strp("metres"), f64(5)},
		{"bare m", f64(1500), strp("m"), f64(1.5)},
		{"kilometers", f64(50), strp("Kilometers"), f64(50)},
		{"km abbrev", f64(21.1), strp("km"), f64(21.1)},
		{"miles", f64(26.2), strp("miles"), f64(26.2 * kmPerMile)},
		{"blank units large value assumed meters", f64(50000), strp(""), f64(50)},
		{"blank units small value assumed km", f64(50), strp(""), f64(50)},
		{"nil units large value assumed meters", f64(42195), nil, f64(42.195)},
		{"nil units small value assumed km", f64(42), nil, f64(42)},
		{"unknown units passthrough", f64(10), strp("furlongs"), f64(10)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := distanceKm(tt.distance, tt.units)
			switch {
			case tt.want == nil && got != nil:
				t.Fatalf("distanceKm = %v, want nil", *got)
			case tt.want != nil && got == nil:
				t.Fatalf("distanceKm = nil, want %v", *tt.want)
			case tt.want != nil && got != nil:
				if diff := *got - *tt.want; diff > 1e-9 || diff < -1e-9 {
					t.Errorf("distanceKm = %v, want %v", *got, *tt.want)
				}
			}
		})
	}
}
