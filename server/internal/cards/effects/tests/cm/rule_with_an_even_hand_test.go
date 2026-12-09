package testscm

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const evenHandOracle = "23a31434-6923-47bb-9d6e-ae774573116e"

func TestRuleWithAnEvenHandIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(evenHandOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.CantAttackWithOddNumber {
		t.Fatalf("Rule with an Even Hand: registered %v, %+v", ok, spec.Completeness)
	}
}

// From the command zone: an odd declaration is refused until one attacker
// is taken back, and "whenever you attack" doubles the chosen creature's
// power.
func TestRuleWithAnEvenHandFromTheCommandZone(t *testing.T) {
	g, me := consTable(t, consCard("Rule with an Even Hand", evenHandOracle))
	consBegin(t, g)
	for g.Turn.ActiveSeat != 0 || g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	opp := g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 3, 3)
	c := effectstest.B12Creature(g, me.ID, "C", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{a, b, c} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	if err := g.PassPriority(); !errors.Is(err, game.ErrAttackLimit) {
		t.Fatalf("passing over three attackers: got %v, want the even-number refusal", err)
	}
	if err := g.UndeclareAttacker(me.ID, c); err != nil {
		t.Fatalf("UndeclareAttacker: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("passing over two attackers: %v", err)
	}
	effectstest.AnswerPickTarget(t, g, b)
	effectstest.PassPriorityAroundTable(t, g)
	for _, card := range g.Battlefield.Cards {
		if card.InstanceID == b && card.CurrentPower() != 6 {
			t.Errorf("B's power is %d after the trigger, want 6", card.CurrentPower())
		}
		if card.InstanceID == c && (card.AttackingTarget != uuid.Nil || card.Tapped) {
			t.Error("the creature taken back attacks or stayed tapped")
		}
	}
}
