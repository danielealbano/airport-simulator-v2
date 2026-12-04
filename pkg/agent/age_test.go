package agent

import "testing"

func TestGenderString(t *testing.T) {
	tests := []struct {
		g    Gender
		want string
	}{
		{GenderMale, "male"},
		{GenderFemale, "female"},
		{GenderOther, "other"},
	}

	for _, tt := range tests {
		if got := tt.g.String(); got != tt.want {
			t.Errorf("Gender(%d).String() = %s, want %s", tt.g, got, tt.want)
		}
	}
}

func TestAgeCategoryString(t *testing.T) {
	tests := []struct {
		ac   AgeCategory
		want string
	}{
		{AgeCategoryChild, "child"},
		{AgeCategoryYoungAdult, "young_adult"},
		{AgeCategoryAdult, "adult"},
		{AgeCategoryMiddleAge, "middle_age"},
		{AgeCategorySenior, "senior"},
	}

	for _, tt := range tests {
		if got := tt.ac.String(); got != tt.want {
			t.Errorf("AgeCategory(%d).String() = %s, want %s", tt.ac, got, tt.want)
		}
	}
}

func TestAgentAgeCategory(t *testing.T) {
	tests := []struct {
		age  int
		want AgeCategory
	}{
		{5, AgeCategoryChild},
		{12, AgeCategoryChild},
		{13, AgeCategoryYoungAdult},
		{25, AgeCategoryYoungAdult},
		{26, AgeCategoryAdult},
		{45, AgeCategoryAdult},
		{46, AgeCategoryMiddleAge},
		{60, AgeCategoryMiddleAge},
		{61, AgeCategorySenior},
		{80, AgeCategorySenior},
	}

	for _, tt := range tests {
		a := &Agent{Age: tt.age}
		if got := a.AgeCategory(); got != tt.want {
			t.Errorf("Agent{Age: %d}.AgeCategory() = %s, want %s", tt.age, got, tt.want)
		}
	}
}

func TestAgeModifierWalkSpeed(t *testing.T) {
	tests := []struct {
		age      int
		wantMin  float32
		wantMax  float32
		category AgeCategory
	}{
		{8, 0.65, 0.75, AgeCategoryChild},      // Child: 0.70
		{20, 1.0, 1.1, AgeCategoryYoungAdult},  // YoungAdult: 1.05
		{35, 0.95, 1.05, AgeCategoryAdult},     // Adult: 1.00
		{55, 0.90, 1.0, AgeCategoryMiddleAge},  // MiddleAge: 0.95
		{70, 0.65, 0.75, AgeCategorySenior},    // Senior: 0.70
	}

	for _, tt := range tests {
		a := &Agent{Age: tt.age}
		got := a.AgeModifierWalkSpeed()
		if got < tt.wantMin || got > tt.wantMax {
			t.Errorf("Agent{Age: %d (%s)}.AgeModifierWalkSpeed() = %f, want between %f and %f",
				tt.age, tt.category, got, tt.wantMin, tt.wantMax)
		}
	}
}

func TestAgeModifierTired(t *testing.T) {
	tests := []struct {
		age      int
		wantMin  float32
		wantMax  float32
		category AgeCategory
	}{
		{8, 0.95, 1.05, AgeCategoryChild},      // Child: 1.00
		{20, 0.80, 0.90, AgeCategoryYoungAdult}, // YoungAdult: 0.85
		{35, 0.95, 1.05, AgeCategoryAdult},     // Adult: 1.00
		{55, 1.10, 1.20, AgeCategoryMiddleAge}, // MiddleAge: 1.15
		{70, 1.30, 1.40, AgeCategorySenior},    // Senior: 1.35
	}

	for _, tt := range tests {
		a := &Agent{Age: tt.age}
		got := a.AgeModifierTired()
		if got < tt.wantMin || got > tt.wantMax {
			t.Errorf("Agent{Age: %d (%s)}.AgeModifierTired() = %f, want between %f and %f",
				tt.age, tt.category, got, tt.wantMin, tt.wantMax)
		}
	}
}

func TestAgeModifierPee(t *testing.T) {
	tests := []struct {
		age      int
		wantMin  float32
		wantMax  float32
		category AgeCategory
	}{
		{8, 0.95, 1.05, AgeCategoryChild},      // Child: 1.00
		{20, 0.85, 0.95, AgeCategoryYoungAdult}, // YoungAdult: 0.90
		{35, 0.95, 1.05, AgeCategoryAdult},     // Adult: 1.00
		{55, 1.10, 1.20, AgeCategoryMiddleAge}, // MiddleAge: 1.15
		{70, 1.35, 1.45, AgeCategorySenior},    // Senior: 1.40
	}

	for _, tt := range tests {
		a := &Agent{Age: tt.age}
		got := a.AgeModifierPee()
		if got < tt.wantMin || got > tt.wantMax {
			t.Errorf("Agent{Age: %d (%s)}.AgeModifierPee() = %f, want between %f and %f",
				tt.age, tt.category, got, tt.wantMin, tt.wantMax)
		}
	}
}

func TestAgeModifiersConsistency(t *testing.T) {
	// Test that seniors walk slower and have higher need rates than adults
	senior := &Agent{Age: 70}
	adult := &Agent{Age: 35}

	if senior.AgeModifierWalkSpeed() >= adult.AgeModifierWalkSpeed() {
		t.Error("seniors should walk slower than adults")
	}

	if senior.AgeModifierTired() <= adult.AgeModifierTired() {
		t.Error("seniors should get tired faster than adults")
	}

	if senior.AgeModifierPee() <= adult.AgeModifierPee() {
		t.Error("seniors should have higher pee rate than adults")
	}

	// Young adults should be more energetic
	youngAdult := &Agent{Age: 22}

	if youngAdult.AgeModifierTired() >= adult.AgeModifierTired() {
		t.Error("young adults should tire slower than adults")
	}

	if youngAdult.AgeModifierWalkSpeed() <= adult.AgeModifierWalkSpeed() {
		t.Error("young adults should walk faster than adults")
	}
}




