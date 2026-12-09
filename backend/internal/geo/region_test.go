package geo_test

import (
	"testing"

	"github.com/zeus-monitoring/backend/internal/geo"
)

func TestResolveKnownCountriesAndOceans(t *testing.T) {
	tests := []struct {
		name     string
		lat, lng float32
		country  string
	}{
		{"Tokyo", 35.6762, 139.6503, "Japan"},
		{"Bengaluru", 12.9716, 77.5946, "India"},
		{"Berlin", 52.52, 13.405, "Germany"},
		{"New York", 40.7128, -74.006, "United States"},
		{"Sydney", -33.8688, 151.2093, "Australia"},
		{"South Pacific", -18.3202, 165.7449, "Pacific Ocean"},
	}

	for _, tc := range tests {
		got := geo.Resolve(tc.lat, tc.lng)
		if got.Country != tc.country {
			t.Errorf("%s: expected country %q, got %+v", tc.name, tc.country, got)
		}
		if got.LocationName == "" {
			t.Errorf("%s: expected non-empty locationName", tc.name)
		}
	}
}

func BenchmarkGeoResolve(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = geo.Resolve(-18.3202, 165.7449)
	}
}
