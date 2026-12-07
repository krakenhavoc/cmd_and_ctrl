package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const immersturmBattlefieldOracle = "63640d0d-0e67-4080-8349-f32648cf0fd7"

func immersturmTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	realm := effectstest.PushPermanentForTest(g, me.ID, "Immersturm Battlefield", immersturmBattlefieldOracle, "Enchantment — Realm")
	effectstest.AdvanceToMain(t, g)
	return g, me, realm
}

func TestImmersturmBattlefieldHostsACreature(t *testing.T) {
	g, me, realm := immersturmTable(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, realm, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "R", "R")
	effectstest.RavB2MustActivate(t, g, me.ID, realm, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(theirs)}, "R", "R")
	for _, id := range []uuid.UUID{bear, theirs} {
		if p, tough := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id); p != 4 || tough != 2 {
			t.Errorf("a hosted creature is %d/%d, want 4/2", p, tough)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, id, "haste") {
			t.Error("a hosted creature lacks haste")
		}
	}
	if p := effectstest.EffectivePower(t, g, other); p != 2 || effectstest.HasKeywordOnBattlefield(t, g, other, "haste") {
		t.Error("a creature that was never hosted got the bonus")
	}
	// The Realm leaving ends every hosting.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, realm); err != nil {
		t.Fatalf("move: %v", err)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 2 || effectstest.HasKeywordOnBattlefield(t, g, bear, "haste") {
		t.Error("the bonus outlasted the Realm")
	}
}

func TestImmersturmBattlefieldHostsOnlyAsASorcery(t *testing.T) {
	g, me, realm := immersturmTable(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if err := effectstest.RavB2Activate(t, g, me.ID, realm, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "R", "R"); err == nil {
		t.Error("hosted outside a main phase")
	}
}

// A hosted creature that leaves the battlefield and returns is a new object
// the Realm never hosted (CR 400.7).
func TestImmersturmBattlefieldForgetsACreatureThatLeft(t *testing.T) {
	g, me, realm := immersturmTable(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, realm, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "R", "R")
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, bear); err != nil {
		t.Fatalf("bounce: %v", err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, bear); err != nil {
		t.Fatalf("return: %v", err)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 2 {
		t.Errorf("a returned creature is still hosted: power %d", p)
	}
}
