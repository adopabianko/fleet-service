package service

import "testing"

func TestInside(t *testing.T) {
	g := NewGeofenceService(-6.2088, 106.8456, 50)

	tests := []struct {
		name string
		lat  float64
		lon  float64
		want bool
	}{
		{"tepat di pusat", -6.2088, 106.8456, true},
		{"jarak 30m (masih di dalam)", -6.2086, 106.8456, true},
		{"jarak 100m (di luar)", -6.2097, 106.8456, false},
	}

	for _, tt := range tests {
		got := g.Inside(tt.lat, tt.lon)
		if got != tt.want {
			t.Errorf("%s: expected %v, got %v", tt.name, tt.want, got)
		}
	}
}
