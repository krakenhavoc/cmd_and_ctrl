package effects

import (
	"reflect"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// enters_treasures.go: how many Treasures a "When this enters" row is
// sure to make (#7871, game.TriggeredAbility.EntersTreasures), read off
// its Effect the way source_blind.go reads one, so no card file declares
// it.

// selfPC is the code pointer of Self, the condition WhenThisEnters sets.
var selfPC = reflect.ValueOf(Self).Pointer()

// EntersTreasuresOf is the untapped Treasures row t makes for its
// controller whenever its own object enters. 0 for a row that asks,
// targets, chooses a mode, is gated or has had its condition narrowed, and
// for an Effect that is not a Do of primitives: a hand-written one, whose
// number the registry can't see. Only a CreateToken step of the Do itself
// counts, never one inside an If. A tapped Treasure is not counted.
func EntersTreasuresOf(t game.TriggeredAbility) int {
	if !t.Enters || t.Build != nil || t.OptionalPrompt != nil || t.Modes != nil || t.Targets != nil || t.TargetsFrom != nil ||
		t.HasLegalTarget != nil || t.ActiveWhen.IsGate() || t.AppliesTo == nil || reflect.ValueOf(t.AppliesTo).Pointer() != selfPC {
		return 0
	}
	return treasureSteps(t.Effect)
}

// DeathTreasuresOf is the untapped Treasures row t makes for its
// controller each time it resolves, when t is a death payoff
// (Purpose.DeathPayoff: Pitiless Plunderer's "whenever another creature
// you control dies"), judged84. The same reading as EntersTreasuresOf,
// for a row of any trigger condition: 0 for one that asks, targets,
// chooses a mode or is gated, and for an Effect that is not a Do of
// primitives.
func DeathTreasuresOf(t game.TriggeredAbility) int {
	if !t.Purpose.DeathPayoff || t.Build != nil || t.OptionalPrompt != nil || t.Modes != nil || t.Targets != nil ||
		t.TargetsFrom != nil || t.HasLegalTarget != nil || t.ActiveWhen.IsGate() {
		return 0
	}
	return treasureSteps(t.Effect)
}

// treasureSteps is the untapped Treasures the CreateToken steps of a Do
// make for the row's controller, 0 for an Effect that is not a Do of
// primitives.
func treasureSteps(e Effect) int {
	steps, ok := DoStepsOf(e)
	if !ok {
		return 0
	}
	treasure := TreasureToken().TokenKey
	n := 0
	for _, s := range steps {
		if c, ok := s.(CreateToken); ok && c.Controller == uuid.Nil && c.Template.TokenKey == treasure && !c.Template.Tapped {
			n += max(0, c.N)
		}
	}
	return n
}

// classifyEntersTreasures sets EntersTreasures and DeathTreasures on
// every triggered row of a definition, overwriting whatever the row
// carried.
func classifyEntersTreasures(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		d.Triggered[i].EntersTreasures = EntersTreasuresOf(d.Triggered[i])
		d.Triggered[i].DeathTreasures = DeathTreasuresOf(d.Triggered[i])
	}
}
