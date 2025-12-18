// Package env provides the simulation environment for the airport.
package env

// Weather represents environmental conditions.
type Weather struct {
	Temperature float32 // 0 = freezing, 0.5 = comfortable, 1 = hot
	Rain        float32 // 0-1 intensity
	Snow        float32 // 0-1 intensity
	Humidity    float32 // 0-1
}

// DefaultWeather returns comfortable weather conditions.
func DefaultWeather() Weather {
	return Weather{
		Temperature: 0.5,
		Rain:        0,
		Snow:        0,
		Humidity:    0.4,
	}
}

// ComfortScore returns a 0-1 score where 1 is most comfortable.
func (w *Weather) ComfortScore() float32 {
	// Temperature comfort: 0.5 is ideal
	tempComfort := 1.0 - abs(w.Temperature-0.5)*2

	// Weather discomfort
	weatherPenalty := w.Rain*0.3 + w.Snow*0.4

	// Humidity discomfort at extremes
	humidityPenalty := abs(w.Humidity-0.4) * 0.2

	score := tempComfort - weatherPenalty - humidityPenalty
	return clamp01(score)
}

// PanicModifier returns a multiplier for panic rate based on weather.
func (w *Weather) PanicModifier() float32 {
	// Bad weather increases panic
	return 1.0 + w.Rain*0.3 + w.Snow*0.4 + abs(w.Temperature-0.5)*0.2
}

// TiredModifier returns a multiplier for tired rate based on weather.
func (w *Weather) TiredModifier() float32 {
	// Extreme temperatures increase fatigue
	return 1.0 + abs(w.Temperature-0.5)*0.4 + w.Humidity*0.2
}

func abs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func clamp01(x float32) float32 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

