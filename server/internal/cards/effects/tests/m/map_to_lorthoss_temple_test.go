package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const mapToLorthossTempleOracle = "8ef14bd8-f40a-46cb-adc3-137951ad4e25"

func mapLorthosTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	m := effectstest.PushPermanentForTest(g, me.ID, "Map to Lorthos's Temple", mapToLorthossTempleOracle, "Enchantment — Quest")
	return g, me, m
}

func mapLorthosNotes(g *game.Game, m uuid.UUID) []string {
	var out []string
	g.WithWriteLock(func() { out = g.NotesForEffect(m) })
	return out
}

func mapLorthosCastSorcery(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Divination", "Sorcery", effectstest.OracleByName("Divination"), nil)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestMapToLorthossTempleChecksOffEachObjectiveOnce(t *testing.T) {
	g, me, m := mapLorthosTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Gear", "Artifact", "")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EnterFromHand(t, g, me.ID, "Another Gear", "Artifact", "")
	effectstest.PassPriorityAroundTable(t, g)
	if notes := mapLorthosNotes(g, m); len(notes) != 1 || notes[0] != "Diving Gear" {
		t.Fatalf("notes %v, want [Diving Gear]", notes)
	}
	// An opponent's Merfolk checks nothing off.
	effectstest.EnterFromHand(t, g, g.Seats[1].ID, "Their Merfolk", "Creature — Merfolk", "")
	effectstest.PassPriorityAroundTable(t, g)
	if notes := mapLorthosNotes(g, m); len(notes) != 1 {
		t.Fatalf("an opponent's Merfolk checked something off: %v", notes)
	}
	effectstest.EnterFromHand(t, g, me.ID, "My Merfolk", "Creature — Merfolk Wizard", "")
	effectstest.PassPriorityAroundTable(t, g)
	if notes := mapLorthosNotes(g, m); len(notes) != 2 {
		t.Fatalf("notes %v, want two checked", notes)
	}
	if !g.Battlefield.Contains(m) {
		t.Fatal("sacrificed with two boxes checked")
	}
}

func TestMapToLorthossTempleBecomesLorthosWhenAllThreeAreChecked(t *testing.T) {
	g, me, m := mapLorthosTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "My Merfolk", "Creature — Merfolk", "")
	effectstest.PassPriorityAroundTable(t, g)
	mapLorthosCastSorcery(t, g)
	effectstest.EnterFromHand(t, g, me.ID, "Gear", "Artifact", "")
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(m) {
		t.Fatal("the Map was not sacrificed with all three checked")
	}
	if !me.Graveyard.Contains(m) {
		t.Error("the Map is not in its owner's graveyard")
	}
	var lorthos *game.Card
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Name == "Lorthos, the Tidemaker" && c.Controller == me.ID {
			lorthos = c
		}
	}
	if lorthos == nil {
		t.Fatal("no Lorthos token")
	}
	if !lorthos.IsToken() || !lorthos.HasSupertype("Legendary") || !lorthos.HasSubtype("Octopus") {
		t.Errorf("Lorthos token: %q token %v", lorthos.TypeLine, lorthos.IsToken())
	}
	if p, tough := effectstest.EffectivePower(t, g, lorthos.InstanceID), effectstest.EffectiveToughness(t, g, lorthos.InstanceID); p != 8 || tough != 8 {
		t.Errorf("Lorthos is %d/%d, want 8/8", p, tough)
	}
}

// The token's attack trigger is Lorthos's: pay {8} to tap and freeze.
func TestMapToLorthossTempleLorthosTokenHasItsAttackTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lorthos := effectstest.PushToken(g, me.ID, effects.LorthosToken())
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(lorthos, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if pickTargets := effectstest.LatestPickTarget(g, me.ID); pickTargets == nil {
		t.Fatal("the token's attack trigger asked for no targets")
	}
	_ = theirs
}
