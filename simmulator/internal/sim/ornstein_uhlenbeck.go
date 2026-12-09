package sim

import (
	"hash/fnv"
	"math"
	"math/rand/v2"
)

// OUProcess models a 1D Ornstein-Uhlenbeck mean-reverting stochastic process:
// dX_t = Theta * (Mean - X_t) * dt + Sigma * dW_t.
type OUProcess struct {
	Value float64
	Mean  float64
	Theta float64
	Sigma float64
	Min   float64
	Max   float64
}

// Step advances the process by dtSeconds using the exact discrete-time transition.
func (p *OUProcess) Step(dtSeconds float64, rng *rand.Rand) float64 {
	if dtSeconds <= 0 {
		return p.Value
	}

	decay := math.Exp(-p.Theta * dtSeconds)
	meanPart := p.Value*decay + p.Mean*(1.0-decay)

	var noisePart float64
	if p.Sigma > 0 && p.Theta > 0 {
		stdDev := p.Sigma * math.Sqrt((1.0-math.Exp(-2.0*p.Theta*dtSeconds))/(2.0*p.Theta))
		noisePart = stdDev * rng.NormFloat64()
	}

	next := meanPart + noisePart
	if next < p.Min {
		next = p.Min
	} else if next > p.Max {
		next = p.Max
	}

	p.Value = next
	return p.Value
}

// SensorState holds the simulated device's fixed location and evolving readings.
type SensorState struct {
	Latitude    float64
	Longitude   float64
	Temperature OUProcess
	Humidity    OUProcess
	SequenceNo  int64
	rng         *rand.Rand
}

// NewRandomSensorState initializes a sensor at a random coordinate with random
// starting temperature and humidity values.
func NewRandomSensorState() *SensorState {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newSensorState(rng, rng)
}

// NewDeterministicSensorState initializes a sensor whose coordinates and baseline
// means are deterministically derived from deviceID so restarts stay at the same location.
func NewDeterministicSensorState(deviceID string) *SensorState {
	h := fnv.New64a()
	_, _ = h.Write([]byte(deviceID))
	seed := h.Sum64()
	locRng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	stepRng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newSensorState(locRng, stepRng)
}

func newSensorState(initRng, stepRng *rand.Rand) *SensorState {
	lat := -60.0 + initRng.Float64()*130.0  // [-60, 70]
	lon := -180.0 + initRng.Float64()*360.0 // [-180, 180]

	initTemp := 5.0 + initRng.Float64()*30.0 // [5, 35] °C
	tempMean := initTemp + (initRng.Float64()-0.5)*4.0

	initHum := 25.0 + initRng.Float64()*60.0 // [25, 85] %
	humMean := clamp(initHum+(initRng.Float64()-0.5)*10.0, 20.0, 85.0)

	return &SensorState{
		Latitude:  lat,
		Longitude: lon,
		Temperature: OUProcess{
			Value: initTemp,
			Mean:  tempMean,
			Theta: 0.05,
			Sigma: 0.15,
			Min:   -40.0,
			Max:   85.0,
		},
		Humidity: OUProcess{
			Value: initHum,
			Mean:  humMean,
			Theta: 0.05,
			Sigma: 0.30,
			Min:   0.0,
			Max:   100.0,
		},
		rng: stepRng,
	}
}

// Tick advances temperature and humidity by 1 second using Ornstein-Uhlenbeck progression.
func (s *SensorState) Tick() {
	s.Temperature.Step(1.0, s.rng)
	s.Humidity.Step(1.0, s.rng)
}

// NextSequence increments and returns the monotonic message sequence number.
func (s *SensorState) NextSequence() int64 {
	s.SequenceNo++
	return s.SequenceNo
}

func clamp(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
