package env

import (
	"math/rand"

	"github.com/danielealbano/airport-simulator/pkg/agent"
	"github.com/danielealbano/airport-simulator/pkg/airport"
	"github.com/danielealbano/airport-simulator/pkg/util"
)

// collectDropNodes gathers all drop node types from the outside zone.
func collectDropNodes(ap *airport.Airport) []int {
	drops := make([]int, 0)
	drops = append(drops, ap.GetNodesByTypeZone(airport.ZoneOutside, airport.NodeBusDrop)...)
	drops = append(drops, ap.GetNodesByTypeZone(airport.ZoneOutside, airport.NodeCarDrop)...)
	drops = append(drops, ap.GetNodesByTypeZone(airport.ZoneOutside, airport.NodeTaxiDrop)...)
	return drops
}

func randomNeeds(r *rand.Rand, smokerLevel float32) agent.Needs {
	smoke := float32(0)
	if smokerLevel > 0 {
		smoke = util.Clamp01(r.Float32() * 0.1 * smokerLevel) // Max 10% for heavy smoker
	}
	return agent.Needs{
		Hunger: util.Clamp01(r.Float32() * 0.1), // Max 10%
		Thirst: util.Clamp01(r.Float32() * 0.1), // Max 10%
		Pee:    util.Clamp01(r.Float32() * 0.1), // Max 10%
		Poo:    util.Clamp01(r.Float32() * 0.1), // Max 10%
		Tired:  util.Clamp01(r.Float32() * 0.1), // Max 10%
		Social: util.Clamp01(r.Float32() * 0.1), // Max 10%
		Panic:  0,                               // Always 0 at start
		Smoke:  smoke,
	}
}

func randomProfile(r *rand.Rand) agent.Profile {
	return agent.Profile{
		Introvert:          r.Float32(),
		StressProne:        r.Float32(),
		Patience:           r.Float32(),
		WorkType:           agent.WorkType(r.Intn(3)),
		SmokerLevel:        randomSmokerLevel(r),
		BladderControl:     0.3 + r.Float32()*0.7, // 0.3-1.0: most people have decent control
		BowelControl:       0.3 + r.Float32()*0.7,
		FatigueControl:     0.3 + r.Float32()*0.7,
		ThermalSensitivity: 0.2 + r.Float32()*0.6, // 0.2-0.8: varying sensitivity to temperature
		ComfortTemp:        18.0 + r.Float32()*6.0, // 18-24°C: individual comfort preferences
	}
}

// randomSmokerLevel assigns smoker level: ~70% non, ~15% light, ~10% medium, ~5% heavy
func randomSmokerLevel(r *rand.Rand) float32 {
	roll := r.Float32()
	switch {
	case roll < 0.70:
		return 0.0
	case roll < 0.85:
		return 0.3
	case roll < 0.95:
		return 0.6
	default:
		return 1.0
	}
}

// randomGender assigns gender: ~50% male, ~48% female, ~2% other
func randomGender(r *rand.Rand) agent.Gender {
	roll := r.Float32()
	switch {
	case roll < 0.50:
		return agent.GenderMale
	case roll < 0.98:
		return agent.GenderFemale
	default:
		return agent.GenderOther
	}
}

// randomAge returns a weighted random age favoring business travelers (25-55).
// Distribution: 5% child (5-12), 15% young adult (18-25), 45% adult (26-45),
// 25% middle age (46-60), 10% senior (61-80)
func randomAge(r *rand.Rand) int {
	roll := r.Float32()
	switch {
	case roll < 0.05:
		// Child: 5-12
		return 5 + r.Intn(8)
	case roll < 0.20:
		// Young adult: 18-25
		return 18 + r.Intn(8)
	case roll < 0.65:
		// Adult: 26-45
		return 26 + r.Intn(20)
	case roll < 0.90:
		// Middle age: 46-60
		return 46 + r.Intn(15)
	default:
		// Senior: 61-80
		return 61 + r.Intn(20)
	}
}

