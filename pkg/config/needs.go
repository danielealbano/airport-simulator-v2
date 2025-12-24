package config

import "errors"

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
	EatGain       float32
	DrinkGain     float32
	PeeGain       float32
	PooGain       float32
	RestGain      float32
	SocialGain    float32
	CalmGain      float32
	SmokeGain     float32
	TalkPanicGain float32 // Proportional reduction: panic *= (1 - TalkPanicGain)

	// Consumption side-effects: eating/drinking increases pee/poo needs
	DrinkToPeeBump float32 // Added to Pee when drinking
	EatToPooBump   float32 // Added to Poo when eating

	// Panic auto-reduction when other needs are under control
	PanicReductionRatePerSec float32 // Rate of panic reduction when calm
	PanicReductionThreshold  float32 // All needs must be below this for panic to reduce

	// Urgency system: involuntary incidents when needs get too high
	UrgencyThreshold      float32 // Need level to start urgency (0.85)
	UrgencyBaseRatePerSec float32 // Base rate: 1/180 = ~3min warning
	PeeIncidentPanic      float32 // Panic increase on pee accident
	PooIncidentPanic      float32 // Panic increase on poo accident
	TiredIncidentPanic    float32 // Panic increase on collapse from exhaustion
}

// DefaultNeedsCfg returns sensible default needs configuration.
func DefaultNeedsCfg() NeedsCfg {
	return NeedsCfg{
		// Rates: reach 1.0 in approximately these times
		HungerRatePerSec: 1.0 / (60 * 60),   // ~1h to full hunger
		ThirstRatePerSec: 1.2 / (60 * 60),   // ~50min to full thirst
		PeeRatePerSec:    0.25 / (60 * 60),  // ~4h to full pee need (slow base, bumped by drinking)
		PooRatePerSec:    0.125 / (60 * 60), // ~8h to full poo need (slow base, bumped by eating)
		TiredRatePerSec:  0.6 / (60 * 60),   // ~1.5h to full tired
		SocialRatePerSec: 0.3 / (60 * 60),   // ~3h to full social need
		PanicRatePerSec:  0.6 / (60 * 60),   // Base rate, modified by context
		SmokeRatePerSec:  1.0 / (60 * 60),   // ~1h to full for heavy smoker (scaled by SmokerLevel)

		// Satisfaction gains
		EatGain:       0.7,
		DrinkGain:     0.7,
		PeeGain:       0.9,
		PooGain:       0.9,
		RestGain:      0.6,
		SocialGain:    0.5,
		CalmGain:      0.6,
		SmokeGain:     0.8,
		TalkPanicGain: 0.15, // TALK reduces panic proportionally: panic *= 0.85

		// Consumption side-effects
		DrinkToPeeBump: 0.25, // Drinking adds 25% to pee need
		EatToPooBump:   0.15, // Eating adds 15% to poo need

		// Panic auto-reduction: if all needs below 40%, panic reduces at 0.3/hour
		PanicReductionRatePerSec: 0.3 / (60 * 60),
		PanicReductionThreshold:  0.4,

		// Urgency system: ~3 min warning time at base control level
		UrgencyThreshold:      0.85,        // Start urgency when need >= 85%
		UrgencyBaseRatePerSec: 1.0 / 180.0, // ~3 min to incident at base rate
		PeeIncidentPanic:      0.30,        // Panic increase on pee accident
		PooIncidentPanic:      0.50,        // Panic increase on poo accident
		TiredIncidentPanic:    0.10,        // Panic increase on collapse
	}
}

// Validate checks that all NeedsCfg values are sensible.
func (c NeedsCfg) Validate() error {
	// Validate rates are non-negative
	if c.HungerRatePerSec < 0 {
		return errors.New("HungerRatePerSec must be non-negative")
	}
	if c.ThirstRatePerSec < 0 {
		return errors.New("ThirstRatePerSec must be non-negative")
	}
	if c.PeeRatePerSec < 0 {
		return errors.New("PeeRatePerSec must be non-negative")
	}
	if c.PooRatePerSec < 0 {
		return errors.New("PooRatePerSec must be non-negative")
	}
	if c.TiredRatePerSec < 0 {
		return errors.New("TiredRatePerSec must be non-negative")
	}
	if c.SocialRatePerSec < 0 {
		return errors.New("SocialRatePerSec must be non-negative")
	}
	if c.PanicRatePerSec < 0 {
		return errors.New("PanicRatePerSec must be non-negative")
	}
	if c.SmokeRatePerSec < 0 {
		return errors.New("SmokeRatePerSec must be non-negative")
	}

	// Validate gains are in [0, 1]
	if c.EatGain < 0 || c.EatGain > 1 {
		return errors.New("EatGain must be in range [0, 1]")
	}
	if c.DrinkGain < 0 || c.DrinkGain > 1 {
		return errors.New("DrinkGain must be in range [0, 1]")
	}
	if c.PeeGain < 0 || c.PeeGain > 1 {
		return errors.New("PeeGain must be in range [0, 1]")
	}
	if c.PooGain < 0 || c.PooGain > 1 {
		return errors.New("PooGain must be in range [0, 1]")
	}
	if c.RestGain < 0 || c.RestGain > 1 {
		return errors.New("RestGain must be in range [0, 1]")
	}
	if c.SocialGain < 0 || c.SocialGain > 1 {
		return errors.New("SocialGain must be in range [0, 1]")
	}
	if c.CalmGain < 0 || c.CalmGain > 1 {
		return errors.New("CalmGain must be in range [0, 1]")
	}
	if c.SmokeGain < 0 || c.SmokeGain > 1 {
		return errors.New("SmokeGain must be in range [0, 1]")
	}
	if c.TalkPanicGain < 0 || c.TalkPanicGain > 1 {
		return errors.New("TalkPanicGain must be in range [0, 1]")
	}

	// Consumption side-effect bumps validation
	if c.DrinkToPeeBump < 0 || c.DrinkToPeeBump > 1 {
		return errors.New("DrinkToPeeBump must be in range [0, 1]")
	}
	if c.EatToPooBump < 0 || c.EatToPooBump > 1 {
		return errors.New("EatToPooBump must be in range [0, 1]")
	}

	// Panic reduction validation
	if c.PanicReductionRatePerSec < 0 {
		return errors.New("PanicReductionRatePerSec must be non-negative")
	}
	if c.PanicReductionThreshold < 0 || c.PanicReductionThreshold > 1 {
		return errors.New("PanicReductionThreshold must be in range [0, 1]")
	}

	// Urgency system validation
	if c.UrgencyThreshold < 0 || c.UrgencyThreshold > 1 {
		return errors.New("UrgencyThreshold must be in range [0, 1]")
	}
	if c.UrgencyBaseRatePerSec < 0 {
		return errors.New("UrgencyBaseRatePerSec must be non-negative")
	}
	if c.PeeIncidentPanic < 0 || c.PeeIncidentPanic > 1 {
		return errors.New("PeeIncidentPanic must be in range [0, 1]")
	}
	if c.PooIncidentPanic < 0 || c.PooIncidentPanic > 1 {
		return errors.New("PooIncidentPanic must be in range [0, 1]")
	}
	if c.TiredIncidentPanic < 0 || c.TiredIncidentPanic > 1 {
		return errors.New("TiredIncidentPanic must be in range [0, 1]")
	}

	return nil
}
