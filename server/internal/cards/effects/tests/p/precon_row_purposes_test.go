package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// precon_row_purposes_test.go — #7081: two precon rows that declared
// nothing the heuristic prices. Growth Spiral declared only `value`, so
// its draw was priced at nothing (0 of 94 windows, m3c-tricky-terrain);
// Chitterspitter's Squirrel row declared only `makes_blocker`, so #7011's
// token body was not read (0 of 21 windows, two blc precons).

func TestGrowthSpiralDeclaresItsDraw(t *testing.T) {
	spec, ok := effects.Lookup("34bcc217-dd91-45a0-90d7-a94d02f1f317")
	if !ok {
		t.Fatal("Growth Spiral is not registered")
	}
	if spec.Purpose.Draws != 1 || !spec.Purpose.Answers.Has(game.AnswerValue) {
		t.Errorf("Growth Spiral declares %+v, want one draw and `value`", spec.Purpose)
	}
}

func TestChitterspitterDeclaresItsSquirrel(t *testing.T) {
	spec, ok := effects.Lookup("4a338863-d599-46e7-9c30-e11b898ae1b0")
	if !ok || len(spec.Activated) != 1 {
		t.Fatal("Chitterspitter is not registered with one activated row")
	}
	p := spec.Activated[0].Purpose
	if p.Tokens != 1 || p.CreatureTokens != 1 || p.CreatureTokenPower != 1 || p.CreatureTokenToughness != 1 {
		t.Errorf("Chitterspitter's row declares %+v, want one 1/1 creature token", p)
	}
}

// #7081: an Aura's "exile enchanted creature" says what it removes, and a
// land put from the hand says where it comes from.
func TestHostExileAndHandLandPurposes(t *testing.T) {
	for name, id := range map[string]string{
		"Redemption Arc": "c22e5fc6-9b4e-4197-b472-70d168eb4330", "Choking Restraints": "42bc33dd-3bba-462d-b272-2e8bd58c649e",
	} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Fatalf("%s is not registered", name)
		}
		if !spec.Activated[0].Purpose.ExilesHost {
			t.Errorf("%s's exile does not declare ExilesHost", name)
		}
	}
	spec, ok := effects.Lookup("34bcc217-dd91-45a0-90d7-a94d02f1f317")
	if !ok {
		t.Fatal("Growth Spiral is not registered")
	}
	if p := spec.Purpose; p.Lands != 1 || p.LandsUntapped != 1 || !p.LandsFromHand {
		t.Errorf("Growth Spiral declares %+v, want one untapped land from the hand", p)
	}
}

// #7071: Nantuko Slicer's kicked clause duplicates a card into its
// controller's hand, whoever owns the graveyard, on a trigger that builds
// its clauses as it fires.
func TestNantukoSlicerDeclaresToHand(t *testing.T) {
	slicer := lookupSpec(t, "Nantuko Slicer", "e6ea1ff2-0cfc-46cb-845c-06faf98cd388")
	if ts := slicer.Triggered[0].Purpose.Targets; ts == nil || len(ts.List()) != 1 || ts.List()[0] != effects.ToHandTarget(1) {
		t.Errorf("Nantuko Slicer declares %+v, want ToHand on slot 1", ts)
	}
}

// #6665, #7041: the rows that cheat a card out say which.
func TestRowsThatCheatACardOutDeclareIt(t *testing.T) {
	if p := lookupSpec(t, "Perception Bobblehead", "f0bcdc43-c43d-4ce7-a283-b8dcab4fc497").Activated[0].Purpose; p.FreeCastTop != "Bobblehead" || p.FreeCastMaxManaValue != 3 {
		t.Errorf("Perception Bobblehead declares %+v", p)
	}
	// #7941: Aetherworks Marvel's fixed six cards, no mana-value cap.
	if p := lookupSpec(t, "Aetherworks Marvel", "470ec98e-120c-446d-ade6-7d80aa836b55").Activated[0].Purpose; p.FreeCastTopCount != 6 || p.FreeCastTop != "" || p.FreeCastMaxManaValue != 0 {
		t.Errorf("Aetherworks Marvel declares %+v", p)
	}
	if p := lookupSpec(t, "Dauthi Voidwalker", "f1c2dbe2-fbe0-4058-bdf1-91d1b1832786").Activated[0].Purpose; p.FreePlayExiled != "void" {
		t.Errorf("Dauthi Voidwalker declares %+v", p)
	}
	if p := lookupSpec(t, "Eladamri, Korvecdal", "9aff3d55-e25d-4f06-a783-c3aa9eb9fd50").Activated[0].Purpose; !p.PutsCreatureFromHandOrTop {
		t.Errorf("Eladamri declares %+v", p)
	}
	o := lookupSpec(t, "Lobelia, Defender of Bag End", "0f2e3e2e-9857-4be5-9bf0-62da1cc147fc").Activated[0].Modes.Options
	if o[0].Purpose.FreePlayExiled != game.FreePlayFromSource || o[1].Purpose.LoseLifeEachOpponent != 2 || o[1].Purpose.LifeGain != 2 {
		t.Errorf("Lobelia's modes declare %+v and %+v", o[0].Purpose, o[1].Purpose)
	}
}

func lookupSpec(t *testing.T, name, id string) effects.Spec {
	t.Helper()
	spec, ok := effects.Lookup(id)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	return spec
}
