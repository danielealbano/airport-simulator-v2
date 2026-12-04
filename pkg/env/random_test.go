package env

import (
	"math"
	"math/rand"
	"testing"
)

func TestRandomSeparatedValue(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	minSep := float32(0.1)
	maxVal := float32(0.5)

	// Test multiple iterations to ensure separation is maintained
	for i := 0; i < 1000; i++ {
		ref := r.Float32() * maxVal
		val := randomSeparatedValue(r, ref, minSep, maxVal)

		// Check value is in valid range
		if val < 0 || val > maxVal {
			t.Errorf("value %f out of range [0, %f]", val, maxVal)
		}

		// Check separation
		diff := float32(math.Abs(float64(val - ref)))
		if diff < minSep-0.001 { // Small epsilon for float comparison
			t.Errorf("separation violation: ref=%f, val=%f, diff=%f < minSep=%f",
				ref, val, diff, minSep)
		}
	}
}

func TestRandomNeeds_Separation(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	minSep := float32(0.1)

	// Test multiple agents
	for i := 0; i < 100; i++ {
		needs := randomNeeds(r, 0)

		// Check hunger/thirst separation
		diff := float32(math.Abs(float64(needs.Hunger - needs.Thirst)))
		if diff < minSep-0.001 {
			t.Errorf("hunger/thirst separation violation: hunger=%f, thirst=%f, diff=%f",
				needs.Hunger, needs.Thirst, diff)
		}

		// Check pee/poo separation
		diff = float32(math.Abs(float64(needs.Pee - needs.Poo)))
		if diff < minSep-0.001 {
			t.Errorf("pee/poo separation violation: pee=%f, poo=%f, diff=%f",
				needs.Pee, needs.Poo, diff)
		}

		// Check ranges
		if needs.Hunger > 0.5 || needs.Thirst > 0.5 || needs.Pee > 0.5 ||
			needs.Poo > 0.5 || needs.Tired > 0.5 {
			t.Errorf("need exceeds 50%%: H=%f T=%f P=%f Po=%f Ti=%f",
				needs.Hunger, needs.Thirst, needs.Pee, needs.Poo, needs.Tired)
		}

		// Social should be <= 10%
		if needs.Social > 0.1 {
			t.Errorf("social exceeds 10%%: %f", needs.Social)
		}

		// Panic should be 0
		if needs.Panic != 0 {
			t.Errorf("panic not 0: %f", needs.Panic)
		}
	}
}

