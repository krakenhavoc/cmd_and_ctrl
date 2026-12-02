package testsu

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const walkingDesecrationOracle = "dab6de91-29c1-4bbc-987f-b0e613999d7f"

func TestWalkingDesecrationIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(walkingDesecrationOracle)
	if !ok || spec.Name != "Walking Desecration" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Walking Desecration: ok %v, spec %+v", ok, spec)
	}
}

// walkingDesecrationNamesGoblin activates Walking Desecration for the active
// player in their first main phase and answers "Goblin".
func walkingDesecrationNamesGoblin(t *testing.T, g *game.Game, me *game.Player, walker uuid.UUID) {
	t.Helper()
	effectstest.FloatMana(t, g, me, "{B}")
	if err := g.ActivateCatalogAbility(me.ID, walker, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	effectstest.PassPriorityAroundTable(t, g)
}

// walkingDesecrationRequired reports whether passing out of declare attackers
// with nothing declared is refused for creature `id`.
func walkingDesecrationRequired(g *game.Game, id uuid.UUID) bool {
	err := g.PassPriority()
	var re *game.AttackRequirementError
	return errors.As(err, &re) && re.Attacker == id
}

func TestWalkingDesecrationMakesTheChosenTypeAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	walker := effectstest.B12Push(g, me.ID, "Walking Desecration", "Creature — Zombie", walkingDesecrationOracle, 1, 1)
	goblin := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.AdvanceToMain(t, g)
	walkingDesecrationNamesGoblin(t, g, me, walker)
	effectstest.AdvanceToDeclareAttackersOf(t, g, seat)
	if !walkingDesecrationRequired(g, goblin) {
		t.Fatal("the Goblin was not required to attack")
	}
	if err := g.DeclareAttacker(goblin, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Errorf("the Elf (%s) was required to attack too: %v", elf, err)
	}
}

// CR 611.2c: the set is not locked. A Goblin that enters after the ability
// resolved, and a changeling, must attack too.
func TestWalkingDesecrationBindsCreaturesThatArriveLater(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	walker := effectstest.B12Push(g, me.ID, "Walking Desecration", "Creature — Zombie", walkingDesecrationOracle, 1, 1)
	effectstest.AdvanceToMain(t, g)
	walkingDesecrationNamesGoblin(t, g, me, walker)
	late := effectstest.B12Creature(g, me.ID, "Late Goblin", "Creature — Goblin Warrior", 2, 2)
	shifter := effectstest.ReqCreature(g, me.ID, "Shapeshifter", "", 1, 1, "changeling")
	effectstest.AdvanceToDeclareAttackersOf(t, g, seat)
	if !walkingDesecrationRequired(g, late) {
		t.Fatal("a Goblin that arrived after the ability resolved was not required to attack")
	}
	if err := g.DeclareAttacker(late, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if !walkingDesecrationRequired(g, shifter) {
		t.Fatal("a changeling was not required to attack")
	}
	if err := g.DeclareAttacker(shifter, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Errorf("pass with both attacking: %v", err)
	}
}

// The requirement lasts this turn only.
func TestWalkingDesecrationEndsWithTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	walker := effectstest.B12Push(g, me.ID, "Walking Desecration", "Creature — Zombie", walkingDesecrationOracle, 1, 1)
	goblin := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1)
	effectstest.AdvanceToMain(t, g)
	walkingDesecrationNamesGoblin(t, g, me, walker)
	effectstest.AdvanceToDeclareAttackersOf(t, g, seat)
	if err := g.DeclareAttacker(goblin, g.Seats[(seat+1)%len(g.Seats)].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.B39NextTurnOf(t, g, seat)
	effectstest.AdvanceToDeclareAttackersOf(t, g, seat)
	if walkingDesecrationRequired(g, goblin) {
		t.Error("the requirement outlived the turn")
	}
}
