package agent

// AgeCategory returns the age category for this agent.
func (a *Agent) AgeCategory() AgeCategory {
	switch {
	case a.Age <= 12:
		return AgeCategoryChild
	case a.Age <= 25:
		return AgeCategoryYoungAdult
	case a.Age <= 45:
		return AgeCategoryAdult
	case a.Age <= 60:
		return AgeCategoryMiddleAge
	default:
		return AgeCategorySenior
	}
}

// AgeModifierWalkSpeed returns the walking speed multiplier based on age.
// Children and seniors walk slower, young adults walk slightly faster.
func (a *Agent) AgeModifierWalkSpeed() float32 {
	switch a.AgeCategory() {
	case AgeCategoryChild:
		return 0.70
	case AgeCategoryYoungAdult:
		return 1.05
	case AgeCategoryAdult:
		return 1.00
	case AgeCategoryMiddleAge:
		return 0.95
	case AgeCategorySenior:
		return 0.70
	default:
		return 1.00
	}
}

// AgeModifierTired returns the tiredness rate multiplier based on age.
// Seniors get tired faster, young adults tire slower.
func (a *Agent) AgeModifierTired() float32 {
	switch a.AgeCategory() {
	case AgeCategoryChild:
		return 1.00
	case AgeCategoryYoungAdult:
		return 0.85
	case AgeCategoryAdult:
		return 1.00
	case AgeCategoryMiddleAge:
		return 1.15
	case AgeCategorySenior:
		return 1.35
	default:
		return 1.00
	}
}

// AgeModifierPee returns the pee need rate multiplier based on age.
// Seniors have higher pee frequency, young adults have lower.
func (a *Agent) AgeModifierPee() float32 {
	switch a.AgeCategory() {
	case AgeCategoryChild:
		return 1.00
	case AgeCategoryYoungAdult:
		return 0.90
	case AgeCategoryAdult:
		return 1.00
	case AgeCategoryMiddleAge:
		return 1.15
	case AgeCategorySenior:
		return 1.40
	default:
		return 1.00
	}
}




