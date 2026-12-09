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

	cachedDt     float64
	cachedTheta  float64
	cachedSigma  float64
	cachedDecay  float64
	cachedStdDev float64
}

// Step advances the process by dtSeconds using the exact discrete-time transition.
func (p *OUProcess) Step(dtSeconds float64, rng *rand.Rand) float64 {
	if dtSeconds <= 0 {
		return p.Value
	}

	if dtSeconds != p.cachedDt || p.Theta != p.cachedTheta || p.Sigma != p.cachedSigma {
		p.cachedDecay = math.Exp(-p.Theta * dtSeconds)
		if p.Sigma > 0 && p.Theta > 0 {
			p.cachedStdDev = p.Sigma * math.Sqrt((1.0-math.Exp(-2.0*p.Theta*dtSeconds))/(2.0*p.Theta))
		} else {
			p.cachedStdDev = 0
		}
		p.cachedDt = dtSeconds
		p.cachedTheta = p.Theta
		p.cachedSigma = p.Sigma
	}

	meanPart := p.Value*p.cachedDecay + p.Mean*(1.0-p.cachedDecay)

	var noisePart float64
	if p.cachedStdDev > 0 {
		noisePart = p.cachedStdDev * rng.NormFloat64()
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

// GeoBounds defines the latitude/longitude bounding box for simulated devices.
type GeoBounds struct {
	MinLat float64
	MaxLat float64
	MinLon float64
	MaxLon float64
}

// DefaultGeoBounds returns global latitude/longitude bounds.
func DefaultGeoBounds() GeoBounds {
	return GeoBounds{
		MinLat: -60.0,
		MaxLat: 70.0,
		MinLon: -180.0,
		MaxLon: 180.0,
	}
}

// NewRandomSensorState initializes a sensor at a random coordinate with random
// starting temperature and humidity values.
func NewRandomSensorState() *SensorState {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newSensorState(rng, rng, DefaultGeoBounds())
}

// NewDeterministicSensorState initializes a sensor whose coordinates and baseline
// means are deterministically derived from deviceID within DefaultGeoBounds.
func NewDeterministicSensorState(deviceID string) *SensorState {
	return NewDeterministicSensorStateInBounds(deviceID, DefaultGeoBounds())
}

// NewDeterministicSensorStateInBounds initializes a sensor whose coordinates and
// baseline means are deterministically derived from deviceID within bounds.
func NewDeterministicSensorStateInBounds(deviceID string, bounds GeoBounds) *SensorState {
	h := fnv.New64a()
	_, _ = h.Write([]byte(deviceID))
	seed := h.Sum64()
	locRng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	stepRng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newSensorState(locRng, stepRng, bounds)
}

func newSensorState(initRng, stepRng *rand.Rand, bounds GeoBounds) *SensorState {
	if bounds.MinLat > bounds.MaxLat {
		bounds.MinLat, bounds.MaxLat = bounds.MaxLat, bounds.MinLat
	}
	if bounds.MinLon > bounds.MaxLon {
		bounds.MinLon, bounds.MaxLon = bounds.MaxLon, bounds.MinLon
	}
	lat := bounds.MinLat + initRng.Float64()*(bounds.MaxLat-bounds.MinLat)
	lon := bounds.MinLon + initRng.Float64()*(bounds.MaxLon-bounds.MinLon)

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
	s.TickBy(1.0)
}

// TickBy advances temperature and humidity by dtSeconds using Ornstein-Uhlenbeck progression.
func (s *SensorState) TickBy(dtSeconds float64) {
	s.Temperature.Step(dtSeconds, s.rng)
	s.Humidity.Step(dtSeconds, s.rng)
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
