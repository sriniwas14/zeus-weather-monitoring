package sim_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/zeus-monitoring/simmulator/internal/sim"
)

func TestNewRandomSensorStateBounds(t *testing.T) {
	s := sim.NewRandomSensorState()

	if s.Latitude < -60 || s.Latitude > 70 {
		t.Fatalf("latitude out of bounds: %v", s.Latitude)
	}
	if s.Longitude < -180 || s.Longitude > 180 {
		t.Fatalf("longitude out of bounds: %v", s.Longitude)
	}
	if s.Temperature.Value < 5 || s.Temperature.Value > 35 {
		t.Fatalf("initial temperature out of bounds: %v", s.Temperature.Value)
	}
	if s.Humidity.Value < 25 || s.Humidity.Value > 85 {
		t.Fatalf("initial humidity out of bounds: %v", s.Humidity.Value)
	}
}

func TestOUProcessMeanReversionAndClamping(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	p := sim.OUProcess{
		Value: 35.0,
		Mean:  20.0,
		Theta: 0.2,
		Sigma: 0.0,
		Min:   0.0,
		Max:   40.0,
	}

	prev := p.Value
	for i := 0; i < 20; i++ {
		next := p.Step(1.0, rng)
		if next >= prev {
			t.Fatalf("expected deterministic reversion toward mean 20.0: prev=%v next=%v", prev, next)
		}
		prev = next
	}

	// Verify clamping with large volatility.
	noisy := sim.OUProcess{
		Value: 50.0,
		Mean:  50.0,
		Theta: 0.1,
		Sigma: 500.0,
		Min:   0.0,
		Max:   100.0,
	}
	for i := 0; i < 100; i++ {
		v := noisy.Step(1.0, rng)
		if math.IsNaN(v) || v < 0.0 || v > 100.0 {
			t.Fatalf("value escaped clamp bounds [0,100]: %v", v)
		}
	}
}

func TestSensorStateTickAndSequence(t *testing.T) {
	s := sim.NewRandomSensorState()
	for i := 0; i < 10; i++ {
		s.Tick()
	}
	if s.Humidity.Value < 0 || s.Humidity.Value > 100 {
		t.Fatalf("humidity out of [0,100]: %v", s.Humidity.Value)
	}
	if got := s.NextSequence(); got != 1 {
		t.Fatalf("expected sequence 1, got %d", got)
	}
	if got := s.NextSequence(); got != 2 {
		t.Fatalf("expected sequence 2, got %d", got)
	}
}

func TestDeterministicSensorStateCoordinates(t *testing.T) {
	a1 := sim.NewDeterministicSensorState("sim-1")
	a2 := sim.NewDeterministicSensorState("sim-1")
	b := sim.NewDeterministicSensorState("sim-2")

	if a1.Latitude != a2.Latitude || a1.Longitude != a2.Longitude {
		t.Fatalf("expected identical coordinates for sim-1: (%v,%v) vs (%v,%v)", a1.Latitude, a1.Longitude, a2.Latitude, a2.Longitude)
	}
	if a1.Latitude == b.Latitude && a1.Longitude == b.Longitude {
		t.Fatalf("expected different coordinates for sim-1 and sim-2")
	}
}

func TestDeterministicSensorStateInBounds(t *testing.T) {
	bounds := sim.GeoBounds{
		MinLat: 8.0,
		MaxLat: 37.0,
		MinLon: 68.0,
		MaxLon: 97.0,
	}
	for _, id := range []string{"sim-1", "sim-2", "sim-3", "sim-4", "sim-5"} {
		s := sim.NewDeterministicSensorStateInBounds(id, bounds)
		if s.Latitude < bounds.MinLat || s.Latitude > bounds.MaxLat {
			t.Fatalf("%s latitude %v out of [%v,%v]", id, s.Latitude, bounds.MinLat, bounds.MaxLat)
		}
		if s.Longitude < bounds.MinLon || s.Longitude > bounds.MaxLon {
			t.Fatalf("%s longitude %v out of [%v,%v]", id, s.Longitude, bounds.MinLon, bounds.MaxLon)
		}
	}
}

func BenchmarkOUStep(b *testing.B) {
	s := sim.NewDeterministicSensorState("sim-1")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Tick()
	}
}
