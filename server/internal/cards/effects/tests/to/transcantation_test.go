package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// transcantation_test.go — S82 GAP11 batch k002 (#6479, seam S11-02):
// Transcantation turns a spell on the stack into Lightning Bolt, through
// the real engine.

const (
	transcantationOracle = "0855d618-4bfb-4536-8ffa-b61dc56c270f"
	transcantationShock  = "a9d288b8-cdc1-4e55-a0c9-d6edfc95e65d"
	transcantationDivine = "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"
)

func transcantationGame(t *testing.T) *game.Game {
	t.Helper()
	effectstest.WithSeam1102CardPool(t, game.Card{
		Name: "Lightning Bolt", OracleID: effectstest.LightningBoltOracle, TypeLine: "Instant",
		ManaCost: "{R}", Colors: []string{"R"},
	})
	return effectstest.NewCatalogGame(t)
}

func TestTranscantationIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, transcantationOracle, "Transcantation")
}

func TestTranscantationShockBecomesBoltAndKeepsItsTarget(t *testing.T) {
	g := transcantationGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	shock := effectstest.CastCatalogSpell(t, g, "Shock", "Instant", transcantationShock, effectstest.CardRefs(ogre))
	effectstest.CastCatalogSpell(t, g, "Transcantation", "Instant", transcantationOracle, effectstest.B16TargetCard(shock))
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(shock)
	if !ok || c.Name != "Lightning Bolt" || c.OracleID != effectstest.LightningBoltOracle {
		t.Fatalf("the Shock is %q (%s) on the stack, want Lightning Bolt", c.Name, c.OracleID)
	}
	p := effectstest.LatestRetarget(g, me.ID)
	if p == nil {
		t.Fatal("its controller was not offered new targets")
	}
	if err := g.ResolveRetarget(p.ID, me.ID, nil); err != nil {
		t.Fatalf("keeping the target: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ogre) {
		t.Error("the 3/3 survived: the spell dealt Shock's 2 damage, not Lightning Bolt's 3")
	}
	if !me.Graveyard.Contains(shock) {
		t.Fatal("the spell is not in its owner's graveyard")
	}
	for _, gc := range me.Graveyard.Cards {
		if gc.InstanceID == shock && gc.Name != "Shock" {
			t.Errorf("CR 400.7: the card in the graveyard is %q, want Shock", gc.Name)
		}
	}
}

func TestTranscantationControllerMayChooseANewTarget(t *testing.T) {
	g := transcantationGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	shock := effectstest.CastCatalogSpell(t, g, "Shock", "Instant", transcantationShock, effectstest.CardRefs(ogre))
	effectstest.CastCatalogSpell(t, g, "Transcantation", "Instant", transcantationOracle, effectstest.B16TargetCard(shock))
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestRetarget(g, me.ID)
	if p == nil {
		t.Fatal("no new-targets prompt")
	}
	before := effectstest.LifeOf(g, opp.ID)
	if err := g.ResolveRetarget(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}); err != nil {
		t.Fatalf("choosing the opponent: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != before-3 {
		t.Errorf("the opponent's life %d -> %d, want 3 damage", before, got)
	}
	if !g.Battlefield.Contains(ogre) {
		t.Error("the old target was hit too")
	}
}

func TestTranscantationOnAnUntargetedSpellLeavesABoltWithNoTarget(t *testing.T) {
	g := transcantationGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	hand := me.Hand.Size()
	div := effectstest.CastCatalogSpell(t, g, "Divination", "Sorcery", transcantationDivine, nil)
	effectstest.CastCatalogSpell(t, g, "Transcantation", "Instant", transcantationOracle, effectstest.B16TargetCard(div))
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestRetarget(g, me.ID); p != nil {
		t.Fatal("a spell with no target was offered a new one (CR 115.7d changes targets, never adds them)")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d -> %d: the Divination still drew", hand, got)
	}
	if !me.Graveyard.Contains(div) {
		t.Error("the spell did not leave the stack")
	}
}

func TestTranscantationTargetsOnlyAnInstantOrSorcerySpell(t *testing.T) {
	g := transcantationGame(t)
	bears := effectstest.CastHoldCreatureNoResolve(t, g, "Grizzly Bears", "Creature — Bear", "14c8f55d-d177-4c25-a931-ebeb9e6062a0", 2, 2)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Transcantation", "Instant", transcantationOracle, effectstest.B16TargetCard(bears)); err == nil {
		t.Error("Transcantation targeted a creature spell")
	}
}
