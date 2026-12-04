package agent

import (
	"testing"

	"github.com/danielealbano/airport-simulator/pkg/airport"
)

func TestStageString(t *testing.T) {
	tests := []struct {
		s    Stage
		want string
	}{
		{StageToEntrance, "to_entrance"},
		{StageToCheckin, "to_checkin"},
		{StageToSecurity, "to_security"},
		{StageToGate, "to_gate"},
		{StageDone, "done"},
	}

	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("Stage(%d).String() = %s, want %s", tt.s, got, tt.want)
		}
	}
}

func TestActionString(t *testing.T) {
	tests := []struct {
		a    Action
		want string
	}{
		{ActFood_0, "food_0"},
		{ActFood_1, "food_1"},
		{ActFood_2, "food_2"},
		{ActPee_0, "pee_0"},
		{ActPoo_0, "poo_0"},
		{ActTalkToPassenger, "talk_to_passenger"},
		{ActWait, "wait"},
		{ActEnterAirport, "enter_airport"},
		{ActCheckin, "checkin"},
		{ActSecurityEntry, "security_entry"},
		{ActBoard, "board"},
	}

	for _, tt := range tests {
		if got := tt.a.String(); got != tt.want {
			t.Errorf("Action(%d).String() = %s, want %s", tt.a, got, tt.want)
		}
	}
}

func TestActionIsGroundAction(t *testing.T) {
	// Only ActWait is a ground action now
	if !ActWait.IsGroundAction() {
		t.Error("wait should be ground action")
	}

	nonGroundActions := []Action{ActFood, ActDrink, ActPee, ActPoo, ActBench, ActEnterAirport, ActCheckin}
	for _, a := range nonGroundActions {
		if a.IsGroundAction() {
			t.Errorf("%s should not be ground action", a.String())
		}
	}
}

func TestActionRequiresPOI(t *testing.T) {
	// All choice actions require POIs
	poiActions := []Action{ActFood_0, ActDrink_0, ActPee_0, ActPoo_0, ActBench_0, ActSocial_0, ActCalm_0, ActSmoke_0}
	for _, a := range poiActions {
		if !a.RequiresPOI() {
			t.Errorf("%s should require POI", a.String())
		}
	}

	// Indexed variants also require POIs
	if !ActFood_1.RequiresPOI() {
		t.Error("ActFood_1 should require POI")
	}
	if !ActFood_2.RequiresPOI() {
		t.Error("ActFood_2 should require POI")
	}

	// Fixed actions don't require POIs (except stage actions)
	nonPOIActions := []Action{ActWait, ActTalkToPassenger}
	for _, a := range nonPOIActions {
		if a.RequiresPOI() {
			t.Errorf("%s should not require POI", a.String())
		}
	}
}

func TestActionServiceTime(t *testing.T) {
	// Verify some actions have expected times
	if ActFood.ServiceTimeSec() != 180 {
		t.Errorf("food should take 180s, got %v", ActFood.ServiceTimeSec())
	}
	if ActPee.ServiceTimeSec() != 45 {
		t.Errorf("pee should take 45s, got %v", ActPee.ServiceTimeSec())
	}
	if ActPoo.ServiceTimeSec() != 120 {
		t.Errorf("poo should take 120s, got %v", ActPoo.ServiceTimeSec())
	}
	// Indexed variants should have same service time
	if ActFood_1.ServiceTimeSec() != ActFood_0.ServiceTimeSec() {
		t.Error("ActFood_1 should have same service time as ActFood_0")
	}
}

func TestNeedsToSlice(t *testing.T) {
	n := Needs{
		Hunger: 0.1,
		Thirst: 0.2,
		Pee:    0.3,
		Poo:    0.4,
		Tired:  0.5,
		Social: 0.6,
		Panic:  0.7,
	}

	slice := n.ToSlice()
	if len(slice) != NeedsCount {
		t.Errorf("expected %d needs, got %d", NeedsCount, len(slice))
	}

	if slice[0] != 0.1 || slice[2] != 0.3 || slice[6] != 0.7 {
		t.Error("slice values don't match needs")
	}
}

func TestAgentIsIdle(t *testing.T) {
	a := &Agent{Arrived: true}
	if !a.IsIdle() {
		t.Error("arrived agent with no task should be idle")
	}

	// Non-arrived agent should not be idle
	a.Arrived = false
	if a.IsIdle() {
		t.Error("non-arrived agent should not be idle")
	}
	a.Arrived = true

	a.Walking.Active = true
	if a.IsIdle() {
		t.Error("walking agent should not be idle")
	}

	a.Walking.Active = false
	a.Task.Active = true
	if a.IsIdle() {
		t.Error("agent with task should not be idle")
	}

	a.Task.Active = false
	a.Done = true
	if a.IsIdle() {
		t.Error("done agent should not be idle")
	}
}

func TestLegalActions_Done(t *testing.T) {
	a := &Agent{Done: true}
	checker := &LegalActionsChecker{Phase: PhaseFull}

	legal := LegalActions(a, checker)

	for i, l := range legal {
		if l {
			t.Errorf("done agent should have no legal actions, but %s is legal", Action(i).String())
		}
	}
}

func TestLegalActions_EarlyPhase(t *testing.T) {
	a := &Agent{Zone: airport.ZoneLandside, Stage: StageToCheckin}
	checker := &LegalActionsChecker{Phase: PhaseCheckin}

	legal := LegalActions(a, checker)

	if !legal[ActCheckin] {
		t.Error("checkin should be legal when at checkin stage in landside")
	}
	if legal[ActWait] {
		t.Error("wait should NOT be legal in early phases (Checkin/Security)")
	}
	if legal[ActFood_0] {
		t.Error("food_0 should not be legal in early phase")
	}
}

func TestLegalActions_WaitOnlyInLatePhases(t *testing.T) {
	// TEMPORARY: ActWait is always illegal for testing purposes.
	// All assertions updated to reflect this.
	a := &Agent{Zone: airport.ZoneAirside, Stage: StageToGate}

	// Wait NOT legal in Checkin phase
	checker := &LegalActionsChecker{Phase: PhaseCheckin}
	legal := LegalActions(a, checker)
	if legal[ActWait] {
		t.Error("wait should NOT be legal in PhaseCheckin")
	}

	// Wait NOT legal in Security phase
	checker = &LegalActionsChecker{Phase: PhaseSecurity}
	legal = LegalActions(a, checker)
	if legal[ActWait] {
		t.Error("wait should NOT be legal in PhaseSecurity")
	}

	// Wait NOT legal in Gate phase (agent must make progress)
	checker = &LegalActionsChecker{Phase: PhaseGate}
	legal = LegalActions(a, checker)
	if legal[ActWait] {
		t.Error("wait should NOT be legal in PhaseGate")
	}

	// TEMPORARY: ActWait is always illegal for testing - normally would be legal in PhaseFull
	ap := airport.Generate(airport.DefaultGenerateCfg())
	checker = &LegalActionsChecker{Phase: PhaseFull, Airport: ap}
	legal = LegalActions(a, checker)
	if legal[ActWait] {
		t.Error("wait should NOT be legal (ActWait temporarily disabled)")
	}
}

func TestLegalActions_FullPhase(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	a := &Agent{Zone: airport.ZoneLandside, Stage: StageToCheckin}
	checker := &LegalActionsChecker{
		Airport: ap,
		Phase:   PhaseFull,
	}

	legal := LegalActions(a, checker)

	if !legal[ActCheckin] {
		t.Error("checkin should be legal when at checkin stage in landside")
	}
	if !legal[ActFood_0] {
		t.Error("food_0 should be legal in full phase with food nodes")
	}
	if !legal[ActPee_0] {
		t.Error("pee_0 should be legal with wc nodes")
	}
}

func TestLegalActions_TalkToPassenger(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	a := &Agent{Zone: airport.ZoneLandside, Stage: StageToCheckin}

	// No nearby agents
	checker := &LegalActionsChecker{
		Airport:         ap,
		Phase:           PhaseFull,
		OtherAgentsNear: false,
	}
	legal := LegalActions(a, checker)
	if legal[ActTalkToPassenger] {
		t.Error("talk should not be legal without nearby agents")
	}

	// With nearby agents
	checker.OtherAgentsNear = true
	legal = LegalActions(a, checker)
	if !legal[ActTalkToPassenger] {
		t.Error("talk should be legal with nearby agents")
	}
}

func TestCurriculumPhaseString(t *testing.T) {
	tests := []struct {
		p    CurriculumPhase
		want string
	}{
		{PhaseCheckin, "checkin"},
		{PhaseSecurity, "security"},
		{PhaseGate, "gate"},
		{PhaseFull, "full"},
	}

	for _, tt := range tests {
		if got := tt.p.String(); got != tt.want {
			t.Errorf("CurriculumPhase(%d).String() = %s, want %s", tt.p, got, tt.want)
		}
	}
}

func TestParsePhase(t *testing.T) {
	tests := []struct {
		s    string
		want CurriculumPhase
	}{
		{"checkin", PhaseCheckin},
		{"security", PhaseSecurity},
		{"gate", PhaseGate},
		{"full", PhaseFull},
		{"invalid", PhaseFull}, // Default
	}

	for _, tt := range tests {
		if got := ParsePhase(tt.s); got != tt.want {
			t.Errorf("ParsePhase(%s) = %d, want %d", tt.s, got, tt.want)
		}
	}
}

func TestWorkTypeString(t *testing.T) {
	tests := []struct {
		w    WorkType
		want string
	}{
		{WorkBusiness, "business"},
		{WorkLeisure, "leisure"},
		{WorkFamily, "family"},
	}

	for _, tt := range tests {
		if got := tt.w.String(); got != tt.want {
			t.Errorf("WorkType(%d).String() = %s, want %s", tt.w, got, tt.want)
		}
	}
}

func TestActionCount(t *testing.T) {
	if ActionCount != 30 {
		t.Errorf("expected 30 actions, got %d", ActionCount)
	}
}

func TestNeedsCount(t *testing.T) {
	if NeedsCount != 8 {
		t.Errorf("expected 8 needs, got %d", NeedsCount)
	}
}

func TestAction_IsStageAction(t *testing.T) {
	stageActions := []Action{ActEnterAirport, ActCheckin, ActSecurityEntry, ActBoard}
	for _, a := range stageActions {
		if !a.IsStageAction() {
			t.Errorf("%s should be a stage action", a.String())
		}
	}

	nonStageActions := []Action{ActFood_0, ActDrink_0, ActPee_0, ActPoo_0, ActBench_0, ActSocial_0, ActWait}
	for _, a := range nonStageActions {
		if a.IsStageAction() {
			t.Errorf("%s should not be a stage action", a.String())
		}
	}
}

func TestAction_TargetNodeType_StageActions(t *testing.T) {
	tests := []struct {
		act  Action
		want airport.NodeType
	}{
		{ActEnterAirport, airport.NodeEntrance},
		{ActCheckin, airport.NodeCheckin},
		{ActSecurityEntry, airport.NodeSecurityEntry},
		{ActBoard, airport.NodeGate},
	}

	for _, tt := range tests {
		if got := tt.act.TargetNodeType(); got != tt.want {
			t.Errorf("%s.TargetNodeType() = %s, want %s", tt.act.String(), got.String(), tt.want.String())
		}
	}
}

func TestAction_TargetNodeType_ChoiceActions(t *testing.T) {
	tests := []struct {
		act  Action
		want airport.NodeType
	}{
		{ActFood_0, airport.NodeFood},
		{ActFood_1, airport.NodeFood},
		{ActFood_2, airport.NodeFood},
		{ActDrink_0, airport.NodeDrink},
		{ActPee_0, airport.NodeWC},
		{ActPoo_0, airport.NodeWC},
		{ActBench_0, airport.NodeBench},
		{ActSocial_0, airport.NodeSocialSpot},
		{ActCalm_0, airport.NodeCalmSpot},
		{ActSmoke_0, airport.NodeSmokingArea},
	}

	for _, tt := range tests {
		if got := tt.act.TargetNodeType(); got != tt.want {
			t.Errorf("%s.TargetNodeType() = %s, want %s", tt.act.String(), got.String(), tt.want.String())
		}
	}
}

func TestLegalActions_WaitNotLegalOutside(t *testing.T) {
	// TEMPORARY: ActWait is always illegal for testing purposes.
	// All assertions updated to reflect this.
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	// Agent outside at drop-off should NOT be able to wait (must enter airport)
	a := &Agent{Zone: airport.ZoneOutside, Stage: StageToEntrance}
	checker := &LegalActionsChecker{Airport: ap, Phase: PhaseFull}
	legal := LegalActions(a, checker)

	if legal[ActWait] {
		t.Error("ActWait should NOT be legal in ZoneOutside (must enter airport)")
	}
	if !legal[ActEnterAirport] {
		t.Error("ActEnterAirport should be legal in outside zone")
	}

	// TEMPORARY: ActWait is always illegal - normally would be legal in landside
	a.Zone = airport.ZoneLandside
	a.Stage = StageToCheckin
	legal = LegalActions(a, checker)
	if legal[ActWait] {
		t.Error("ActWait should NOT be legal (ActWait temporarily disabled)")
	}

	// TEMPORARY: ActWait is always illegal - normally would be legal in airside
	a.Zone = airport.ZoneAirside
	a.Stage = StageToGate
	legal = LegalActions(a, checker)
	if legal[ActWait] {
		t.Error("ActWait should NOT be legal (ActWait temporarily disabled)")
	}
}

func TestLegalActions_AtEntranceButNotEntered(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	// Agent physically at entrance (landside zone) but hasn't entered yet
	// This happens with waypoint-decisions mode where zone updates before action completes
	a := &Agent{Zone: airport.ZoneLandside, Stage: StageToEntrance}
	checker := &LegalActionsChecker{Airport: ap, Phase: PhaseFull}
	legal := LegalActions(a, checker)

	// Only ActEnterAirport should be legal - no POIs, no Wait
	if !legal[ActEnterAirport] {
		t.Error("ActEnterAirport should be legal at entrance")
	}
	if legal[ActWait] {
		t.Error("ActWait should NOT be legal when stage is still ToEntrance")
	}
	if legal[ActFood_0] {
		t.Error("POI actions should NOT be legal when stage is still ToEntrance")
	}
	if legal[ActCheckin] {
		t.Error("ActCheckin should NOT be legal when stage is still ToEntrance")
	}
}

func TestLegalActions_StageActions(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	// Outside zone, ToEntrance stage - only ActEnterAirport legal
	a := &Agent{Zone: airport.ZoneOutside, Stage: StageToEntrance}
	checker := &LegalActionsChecker{Airport: ap, Phase: PhaseFull}
	legal := LegalActions(a, checker)

	if !legal[ActEnterAirport] {
		t.Error("ActEnterAirport should be legal in outside zone at ToEntrance stage")
	}
	if legal[ActCheckin] {
		t.Error("ActCheckin should not be legal in outside zone")
	}

	// Landside zone, ToCheckin stage - ActCheckin legal, ActEnterAirport not
	a.Zone = airport.ZoneLandside
	a.Stage = StageToCheckin
	legal = LegalActions(a, checker)

	if !legal[ActCheckin] {
		t.Error("ActCheckin should be legal in landside at ToCheckin stage")
	}
	if legal[ActEnterAirport] {
		t.Error("ActEnterAirport should not be legal in landside")
	}

	// Airside zone, ToGate stage, boarding open - ActBoard legal
	a.Zone = airport.ZoneAirside
	a.Stage = StageToGate
	checker.IsBoardingOpen = true
	legal = LegalActions(a, checker)

	if !legal[ActBoard] {
		t.Error("ActBoard should be legal in airside at ToGate stage when boarding open")
	}

	// Critical need blocks boarding
	a.Needs.Hunger = 1.0
	legal = LegalActions(a, checker)
	if legal[ActBoard] {
		t.Error("ActBoard should not be legal with critical need")
	}
}

func TestLegalActions_PhaseRestrictions(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	t.Run("PhaseCheckin forbids SecurityEntry and Board", func(t *testing.T) {
		// Agent at security stage should not be able to proceed in checkin phase
		a := &Agent{Zone: airport.ZoneLandside, Stage: StageToSecurity}
		checker := &LegalActionsChecker{Airport: ap, Phase: PhaseCheckin}
		legal := LegalActions(a, checker)

		if legal[ActSecurityEntry] {
			t.Error("ActSecurityEntry should not be legal in PhaseCheckin")
		}

		// Agent at gate stage should not be able to board in checkin phase
		a.Zone = airport.ZoneAirside
		a.Stage = StageToGate
		checker.IsBoardingOpen = true
		legal = LegalActions(a, checker)

		if legal[ActBoard] {
			t.Error("ActBoard should not be legal in PhaseCheckin")
		}
	})

	t.Run("PhaseSecurity forbids Board", func(t *testing.T) {
		// Security entry should be allowed
		a := &Agent{Zone: airport.ZoneLandside, Stage: StageToSecurity}
		checker := &LegalActionsChecker{Airport: ap, Phase: PhaseSecurity}
		legal := LegalActions(a, checker)

		if !legal[ActSecurityEntry] {
			t.Error("ActSecurityEntry should be legal in PhaseSecurity")
		}

		// Board should not be allowed
		a.Zone = airport.ZoneAirside
		a.Stage = StageToGate
		checker.IsBoardingOpen = true
		legal = LegalActions(a, checker)

		if legal[ActBoard] {
			t.Error("ActBoard should not be legal in PhaseSecurity")
		}
	})

	t.Run("PhaseGate allows Board with critical needs", func(t *testing.T) {
		a := &Agent{Zone: airport.ZoneAirside, Stage: StageToGate}
		a.Needs.Hunger = 1.0 // Critical need
		checker := &LegalActionsChecker{Airport: ap, Phase: PhaseGate, IsBoardingOpen: true}
		legal := LegalActions(a, checker)

		if !legal[ActBoard] {
			t.Error("ActBoard should be legal in PhaseGate even with critical needs")
		}
	})

	t.Run("PhaseFull blocks Board with critical needs", func(t *testing.T) {
		a := &Agent{Zone: airport.ZoneAirside, Stage: StageToGate}
		a.Needs.Hunger = 1.0 // Critical need
		checker := &LegalActionsChecker{Airport: ap, Phase: PhaseFull, IsBoardingOpen: true}
		legal := LegalActions(a, checker)

		if legal[ActBoard] {
			t.Error("ActBoard should not be legal in PhaseFull with critical needs")
		}

		// Without critical need, should be allowed
		a.Needs.Hunger = 0.5
		legal = LegalActions(a, checker)

		if !legal[ActBoard] {
			t.Error("ActBoard should be legal in PhaseFull without critical needs")
		}
	})
}

func TestAction_IsChoiceAction(t *testing.T) {
	choiceActions := []Action{
		ActFood_0, ActFood_1, ActFood_2,
		ActDrink_0, ActDrink_1, ActDrink_2,
		ActPee_0, ActSmoke_2,
	}
	for _, a := range choiceActions {
		if !a.IsChoiceAction() {
			t.Errorf("%s should be a choice action", a.String())
		}
	}

	fixedActions := []Action{ActWait, ActTalkToPassenger, ActEnterAirport, ActCheckin, ActSecurityEntry, ActBoard}
	for _, a := range fixedActions {
		if a.IsChoiceAction() {
			t.Errorf("%s should not be a choice action", a.String())
		}
	}
}

func TestAction_BaseAction(t *testing.T) {
	tests := []struct {
		act  Action
		want Action
	}{
		{ActFood_0, ActFood_0},
		{ActFood_1, ActFood_0},
		{ActFood_2, ActFood_0},
		{ActDrink_0, ActDrink_0},
		{ActDrink_1, ActDrink_0},
		{ActDrink_2, ActDrink_0},
		{ActSmoke_2, ActSmoke_0},
		// Fixed actions return themselves
		{ActWait, ActWait},
		{ActEnterAirport, ActEnterAirport},
	}

	for _, tt := range tests {
		if got := tt.act.BaseAction(); got != tt.want {
			t.Errorf("%s.BaseAction() = %s, want %s", tt.act.String(), got.String(), tt.want.String())
		}
	}
}

func TestAction_CandidateIndex(t *testing.T) {
	tests := []struct {
		act  Action
		want int
	}{
		{ActFood_0, 0},
		{ActFood_1, 1},
		{ActFood_2, 2},
		{ActDrink_0, 0},
		{ActDrink_1, 1},
		{ActDrink_2, 2},
		// Fixed actions return 0
		{ActWait, 0},
		{ActEnterAirport, 0},
	}

	for _, tt := range tests {
		if got := tt.act.CandidateIndex(); got != tt.want {
			t.Errorf("%s.CandidateIndex() = %d, want %d", tt.act.String(), got, tt.want)
		}
	}
}

func TestLegalActions_CandidateMasking(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	cfg.FoodZone0 = 2 // Only 2 food nodes in landside
	ap := airport.Generate(cfg)

	a := &Agent{Zone: airport.ZoneLandside, Stage: StageToCheckin}

	// CandidateCount returns the actual count
	checker := &LegalActionsChecker{
		Airport: ap,
		Phase:   PhaseFull,
		CandidateCount: func(nodeType airport.NodeType) int {
			if nodeType == airport.NodeFood {
				return 2 // Only 2 food candidates
			}
			return 3 // Others have 3
		},
	}

	legal := LegalActions(a, checker)

	// Food_0 and Food_1 should be legal, Food_2 should not
	if !legal[ActFood_0] {
		t.Error("ActFood_0 should be legal with 2 candidates")
	}
	if !legal[ActFood_1] {
		t.Error("ActFood_1 should be legal with 2 candidates")
	}
	if legal[ActFood_2] {
		t.Error("ActFood_2 should NOT be legal with only 2 candidates")
	}
}

func TestNeedsUrgencyFields(t *testing.T) {
	n := Needs{
		Pee:          0.9,
		PeeUrgency:   0.5,
		Poo:          0.8,
		PooUrgency:   0.3,
		Tired:        0.7,
		TiredUrgency: 0.1,
	}

	if n.PeeUrgency != 0.5 {
		t.Errorf("PeeUrgency should be 0.5, got %v", n.PeeUrgency)
	}
	if n.PooUrgency != 0.3 {
		t.Errorf("PooUrgency should be 0.3, got %v", n.PooUrgency)
	}
	if n.TiredUrgency != 0.1 {
		t.Errorf("TiredUrgency should be 0.1, got %v", n.TiredUrgency)
	}
}

func TestProfileControlTraits(t *testing.T) {
	p := Profile{
		BladderControl: 0.8,
		BowelControl:   0.7,
		FatigueControl: 0.6,
	}

	if p.BladderControl != 0.8 {
		t.Errorf("BladderControl should be 0.8, got %v", p.BladderControl)
	}
	if p.BowelControl != 0.7 {
		t.Errorf("BowelControl should be 0.7, got %v", p.BowelControl)
	}
	if p.FatigueControl != 0.6 {
		t.Errorf("FatigueControl should be 0.6, got %v", p.FatigueControl)
	}
}

func TestTimelineEntry_IsIncident(t *testing.T) {
	entry := TimelineEntry{
		Action:     ActWait,
		IsIncident: true,
	}

	if !entry.IsIncident {
		t.Error("IsIncident should be true")
	}

	normalEntry := TimelineEntry{
		Action:     ActFood_0,
		IsIncident: false,
	}

	if normalEntry.IsIncident {
		t.Error("IsIncident should be false for normal actions")
	}
}

func TestActionHistory_RecordDestChange(t *testing.T) {
	h := &ActionHistory{LastDestChangeSec: -1}

	h.RecordDestChange(100)
	if h.LastDestChangeSec != 100 {
		t.Errorf("LastDestChangeSec should be 100, got %v", h.LastDestChangeSec)
	}
	if len(h.DestChangeEvents) != 1 {
		t.Errorf("should have 1 event, got %d", len(h.DestChangeEvents))
	}

	h.RecordDestChange(150)
	if h.LastDestChangeSec != 150 {
		t.Errorf("LastDestChangeSec should be 150, got %v", h.LastDestChangeSec)
	}
	if len(h.DestChangeEvents) != 2 {
		t.Errorf("should have 2 events, got %d", len(h.DestChangeEvents))
	}
}

func TestActionHistory_CountDestChanges(t *testing.T) {
	h := &ActionHistory{}

	// Record changes at t=100, 150, 200, 250
	h.RecordDestChange(100)
	h.RecordDestChange(150)
	h.RecordDestChange(200)
	h.RecordDestChange(250)

	// Count all within 180s window at t=250 (all 4 events are within 180s)
	count := h.CountDestChanges(250, 180)
	if count != 4 {
		t.Errorf("should count 4 changes in 180s window, got %d", count)
	}

	// Count within 100s window at t=250: 250-t <= 100 => t >= 150, so: 150, 200, 250 = 3 events
	count = h.CountDestChanges(250, 100)
	if count != 3 {
		t.Errorf("should count 3 changes in 100s window (150, 200, 250), got %d", count)
	}

	// Count within 50s window at t=250: 250-t <= 50 => t >= 200, so: 200, 250 = 2 events
	count = h.CountDestChanges(250, 50)
	if count != 2 {
		t.Errorf("should count 2 changes in 50s window (200, 250), got %d", count)
	}

	// Count within 10s window at t=250: only 250 is within
	count = h.CountDestChanges(250, 10)
	if count != 1 {
		t.Errorf("should count 1 change in 10s window (250 only), got %d", count)
	}
}

func TestActionHistory_PruneOldDestChanges(t *testing.T) {
	h := &ActionHistory{}

	// Record changes at various times
	h.DestChangeEvents = []float32{10, 50, 100, 200, 300}

	// Prune events older than 150
	h.pruneOldDestChanges(150)

	if len(h.DestChangeEvents) != 2 {
		t.Errorf("should have 2 events after pruning (200, 300), got %d", len(h.DestChangeEvents))
	}
	if h.DestChangeEvents[0] != 200 || h.DestChangeEvents[1] != 300 {
		t.Errorf("wrong events remaining: %v", h.DestChangeEvents)
	}
}

func TestActionHistory_RecordDestChangePrunesOld(t *testing.T) {
	h := &ActionHistory{}

	// Record at t=0
	h.RecordDestChange(0)

	// Record at t=400 (more than 300s/5min later)
	h.RecordDestChange(400)

	// First event should be pruned (cutoff = 400 - 300 = 100)
	if len(h.DestChangeEvents) != 1 {
		t.Errorf("old event should be pruned, got %d events", len(h.DestChangeEvents))
	}
	if h.DestChangeEvents[0] != 400 {
		t.Errorf("only t=400 event should remain, got %v", h.DestChangeEvents)
	}
}
