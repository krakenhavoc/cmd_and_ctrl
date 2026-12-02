package testsu

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const whipgrassOracle = "098bbee7-df65-4167-9c65-ffa14fc0c6cc"

func TestWhipgrassEntanglerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(whipgrassOracle)
	if !ok || spec.Name != "Whipgrass Entangler" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Whipgrass Entangler: ok %v, spec %+v", ok, spec)
	}
}

// whipgrassGrant activates the Entangler (controlled by `owner`) on `target`
// and resolves it.
func whipgrassGrant(t *testing.T, g *game.Game, owner *game.Player, entangler, target uuid.UUID) {
	t.Helper()
	effectstest.FloatMana(t, g, owner, "{C}{W}")
	if err := g.ActivateCatalogAbility(owner.ID, entangler, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(target)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// The granted creature pays {1} per Cleric on the battlefield, any
// controller's, to attack; another creature attacks free.
func TestWhipgrassEntanglerTaxesTheTargetsAttackPerCleric(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	entangler := effectstest.B12Push(g, me.ID, "Whipgrass Entangler", "Creature — Human Cleric", whipgrassOracle, 1, 3)
	effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Elf Cleric", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	whipgrassGrant(t, g, me, entangler, bear)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.B06AddMana(me, "R")
	if err := g.DeclareAttacker(bear, opp.ID); err == nil {
		t.Fatal("the creature attacked paying {1} with two Clerics on the battlefield")
	}
	if err := g.DeclareAttacker(other, opp.ID); err != nil {
		t.Fatalf("an untaxed creature could not attack: %v", err)
	}
	effectstest.B06AddMana(me, "R")
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("the creature could not attack with {2} for two Clerics: %v", err)
	}
}

// The block half, on an opponent's creature granted during my turn.
func TestWhipgrassEntanglerTaxesTheTargetsBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	entangler := effectstest.B12Push(g, me.ID, "Whipgrass Entangler", "Creature — Human Cleric", whipgrassOracle, 1, 3)
	attacker := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)
	effectstest.AdvanceToMain(t, g)
	whipgrassGrant(t, g, me, entangler, wall)
	effectstest.AttackInto(t, g, map[uuid.UUID]uuid.UUID{attacker: opp.ID})
	if err := g.DeclareBlocker(wall, attacker); err != nil {
		t.Fatalf("staging the block: %v", err)
	}
	if err := g.FinishBlocks(opp.ID); !errors.Is(err, game.ErrBlockTaxUnpaid) {
		t.Fatalf("finishing the block with no mana: %v, want ErrBlockTaxUnpaid", err)
	}
	effectstest.B06AddMana(opp, "G")
	if err := g.FinishBlocks(opp.ID); err != nil {
		t.Errorf("the Wall could not block paying {1} for the one Cleric: %v", err)
	}
}

// "Until end of turn": next turn the creature attacks free.
func TestWhipgrassEntanglerEndsAtEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	entangler := effectstest.B12Push(g, me.ID, "Whipgrass Entangler", "Creature — Human Cleric", whipgrassOracle, 1, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	whipgrassGrant(t, g, me, entangler, bear)
	effectstest.B39NextTurnOf(t, g, 0)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Errorf("the tax outlived the turn: %v", err)
	}
}

// CR 612.2: the granted word is the Entangler's text, so a creature-type
// text change on the Entangler counts that type instead.
func TestWhipgrassEntanglerGrantsTheWordItsTextNames(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	entangler := effectstest.B12Push(g, me.ID, "Whipgrass Entangler", "Creature — Human Cleric", whipgrassOracle, 1, 3)
	effectstest.B12Creature(g, opp.ID, "Elf A", "Creature — Elf", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Elf B", "Creature — Elf", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		if !g.ChangeTextWordForEffect(entangler, entangler, game.TextWordChange{Kind: game.TextWordCreatureType, From: "Cleric", To: "Elf"}, g.UntilEndOfTurnDuration(), "test text change") {
			t.Fatal("text change not registered")
		}
	})
	whipgrassGrant(t, g, me, entangler, bear)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	// Three Elves: the two, and the Entangler, whose type line's Cleric
	// became Elf too (CR 612.1).
	effectstest.B06AddMana(me, "R", "R")
	if err := g.DeclareAttacker(bear, opp.ID); err == nil {
		t.Fatal("attacked paying {2} with three Elves on the battlefield after Cleric became Elf")
	}
	effectstest.B06AddMana(me, "R")
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("could not attack paying {3} for three Elves: %v", err)
	}
}
