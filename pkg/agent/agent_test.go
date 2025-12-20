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
		{ActProgress, "progress"},
		{ActFood, "food"},
		{ActPee, "pee"},
		{ActPoo, "poo"},
		{ActPeeOnGround, "pee_on_ground"},
		{ActPooOnGround, "poo_on_ground"},
		{ActSleepOnGround, "sleep_on_ground"},
		{ActTalkToPassenger, "talk_to_passenger"},
		{ActWait, "wait"},
	}

	for _, tt := range tests {
		if got := tt.a.String(); got != tt.want {
			t.Errorf("Action(%d).String() = %s, want %s", tt.a, got, tt.want)
		}
	}
}

func TestActionIsGroundAction(t *testing.T) {
	groundActions := []Action{ActPeeOnGround, ActPooOnGround, ActSleepOnGround, ActWait}
	nonGroundActions := []Action{ActProgress, ActFood, ActDrink, ActPee, ActPoo, ActBench}

	for _, a := range groundActions {
		if !a.IsGroundAction() {
			t.Errorf("%s should be ground action", a.String())
		}
	}

	for _, a := range nonGroundActions {
		if a.IsGroundAction() {
			t.Errorf("%s should not be ground action", a.String())
		}
	}
}

func TestActionRequiresPOI(t *testing.T) {
	poiActions := []Action{ActFood, ActDrink, ActPee, ActPoo, ActBench, ActSocial, ActCalm}
	nonPOIActions := []Action{ActProgress, ActPeeOnGround, ActPooOnGround, ActSleepOnGround, ActWait}

	for _, a := range poiActions {
		if !a.RequiresPOI() {
			t.Errorf("%s should require POI", a.String())
		}
	}

	for _, a := range nonPOIActions {
		if a.RequiresPOI() {
			t.Errorf("%s should not require POI", a.String())
		}
	}
}

func TestActionServiceTime(t *testing.T) {
	// Just verify some actions have expected times
	if ActFood.ServiceTimeSec() != 180 {
		t.Errorf("food should take 180s, got %v", ActFood.ServiceTimeSec())
	}
	if ActPee.ServiceTimeSec() != 45 {
		t.Errorf("pee should take 45s, got %v", ActPee.ServiceTimeSec())
	}
	if ActPoo.ServiceTimeSec() != 120 {
		t.Errorf("poo should take 120s, got %v", ActPoo.ServiceTimeSec())
	}
}

func TestActionPanicPenalty(t *testing.T) {
	if ActPeeOnGround.PanicPenalty() <= 0 {
		t.Error("pee on ground should have panic penalty")
	}
	if ActPooOnGround.PanicPenalty() <= 0 {
		t.Error("poo on ground should have panic penalty")
	}
	if ActFood.PanicPenalty() != 0 {
		t.Error("food should have no panic penalty")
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
	a := &Agent{Zone: airport.ZoneLandside}
	checker := &LegalActionsChecker{Phase: PhaseCheckin}

	legal := LegalActions(a, checker)

	if !legal[ActProgress] {
		t.Error("progress should be legal")
	}
	if !legal[ActWait] {
		t.Error("wait should be legal")
	}
	if legal[ActFood] {
		t.Error("food should not be legal in early phase")
	}
}

func TestLegalActions_FullPhase(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	a := &Agent{Zone: airport.ZoneLandside}
	checker := &LegalActionsChecker{
		Airport: ap,
		Phase:   PhaseFull,
	}

	legal := LegalActions(a, checker)

	if !legal[ActProgress] {
		t.Error("progress should be legal")
	}
	if !legal[ActFood] {
		t.Error("food should be legal in full phase with food nodes")
	}
	if !legal[ActPee] {
		t.Error("pee should be legal with wc nodes")
	}
}

func TestLegalActions_GroundActions(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	// Agent with low needs
	a := &Agent{
		Zone:  airport.ZoneLandside,
		Needs: Needs{Pee: 0.5, Poo: 0.5, Tired: 0.5},
	}
	checker := &LegalActionsChecker{Airport: ap, Phase: PhaseFull}

	legal := LegalActions(a, checker)
	if legal[ActPeeOnGround] {
		t.Error("pee on ground should not be legal with low need")
	}

	// Agent with high needs
	a.Needs.Pee = 0.9
	a.Needs.Poo = 0.9
	a.Needs.Tired = 0.9

	legal = LegalActions(a, checker)
	if !legal[ActPeeOnGround] {
		t.Error("pee on ground should be legal with high need")
	}
	if !legal[ActPooOnGround] {
		t.Error("poo on ground should be legal with high need")
	}
	if !legal[ActSleepOnGround] {
		t.Error("sleep on ground should be legal with high tired")
	}
}

func TestLegalActions_TalkToPassenger(t *testing.T) {
	cfg := airport.DefaultGenerateCfg()
	ap := airport.Generate(cfg)

	a := &Agent{Zone: airport.ZoneLandside}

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
	if ActionCount != 14 {
		t.Errorf("expected 14 actions, got %d", ActionCount)
	}
}

func TestNeedsCount(t *testing.T) {
	if NeedsCount != 8 {
		t.Errorf("expected 8 needs, got %d", NeedsCount)
	}
}

