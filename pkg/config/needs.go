package config

// NeedsCfg holds configuration for need growth and satisfaction.
type NeedsCfg struct {
	// Growth rates per second
	HungerRatePerSec float32
	ThirstRatePerSec float32
	PeeRatePerSec    float32
	PooRatePerSec    float32
	TiredRatePerSec  float32
	SocialRatePerSec float32
	PanicRatePerSec  float32
	SmokeRatePerSec  float32 // Base rate for heavy smoker, scaled by SmokerLevel

	// Satisfaction amounts when action completes
	EatGain    float32
	DrinkGain  float32
	PeeGain    float32
	PooGain    float32
	RestGain   float32
	SocialGain float32
	CalmGain   float32
	SmokeGain  float32
}

// DefaultNeedsCfg returns sensible default needs configuration.
func DefaultNeedsCfg() NeedsCfg {
	return NeedsCfg{
		// Rates: reach 1.0 in approximately these times
		HungerRatePerSec: 1.0 / (60 * 60),  // ~1h to full hunger
		ThirstRatePerSec: 1.2 / (60 * 60),  // ~50min to full thirst
		PeeRatePerSec:    1.5 / (60 * 60),  // ~40min to full pee need
		PooRatePerSec:    0.5 / (60 * 60),  // ~2h to full poo need
		TiredRatePerSec:  0.6 / (60 * 60),  // ~1.5h to full tired
		SocialRatePerSec: 0.3 / (60 * 60),  // ~3h to full social need
		PanicRatePerSec:  0.6 / (60 * 60),  // Base rate, modified by context
		SmokeRatePerSec:  1.0 / (30 * 60),  // ~30min to full for heavy smoker (scaled by SmokerLevel)

		// Satisfaction gains
		EatGain:    0.7,
		DrinkGain:  0.7,
		PeeGain:    0.9,
		PooGain:    0.9,
		RestGain:   0.6,
		SocialGain: 0.5,
		CalmGain:   0.6,
		SmokeGain:  0.8,
	}
}

