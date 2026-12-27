package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_8064_test.go — #8064: "whenever you gain life,
// target opponent loses that much life" (Vito, Thorn of the Dusk Rose;
// Sanguine Bond) declares its footprint, a targeted loss of the amount
// frozen as the trigger was put on the stack, so Vito beside Sanguine Bond
// no longer asks on every gain.

const (
	vito8064Oracle           = "7336a541-3ae9-4ab2-acb8-f574c0a5b3a9"
	sanguineBond8064Oracle   = "73089a39-a2f6-4aa2-a058-e6551475153d"
	exquisiteBlood8064Oracle = "8f933fae-6c0c-42d7-a817-14760d8285cd"
	cruelCelebrant8064Oracle = "3ee78cfc-0e9e-4737-a7e2-b42f94228040"
)

func gain8064(g *game.Game, player uuid.UUID, n int) {
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, player, n) })
}

// The row declares a targeted loss whose amount is the item's own.
func TestGainDrainRowDeclaresItsFootprint(t *testing.T) {
	for _, oracle := range []string{vito8064Oracle, sanguineBond8064Oracle} {
		rows := game.CatalogTriggers(oracle)
		if len(rows) != 1 {
			t.Fatalf("%s: %d rows", oracle, len(rows))
		}
		fp := rows[0].Footprint
		if len(fp) != 1 || fp[0].Kind != game.FootprintTargetPlayerLosesLife || !fp[0].AmountFromItem {
			t.Errorf("%s: footprint %+v, want one targeted loss of the item's amount", oracle, fp)
		}
	}
}

// The issue's repro: Vito and Sanguine Bond both see one gain of 3, and
// the opponent loses 6 with no prompt.
func TestVitoBesideSanguineBondDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Vito, Thorn of the Dusk Rose", "Legendary Creature — Vampire Cleric", vito8064Oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Sanguine Bond", "Enchantment", sanguineBond8064Oracle, false)
	oppLife := opp.Life
	gain8064(g, me.ID, 3)
	if ch := settleTargetingPlayer(t, g, me.ID, opp.ID); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if opp.Life != oppLife-6 {
		t.Errorf("opponent at %d, want %d", opp.Life, oppLife-6)
	}
}

// Where the order shows, the prompt stays: an opponent the first loss can
// take out of the game, and Exquisite Blood turning the loss into a gain
// that Vito and Bond see again.
func TestGainDrainStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me, opp *game.Player)
		act   func(g *game.Game, me, opp *game.Player)
	}{
		{"the opponent can die partway", func(g *game.Game, me, opp *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Vito, Thorn of the Dusk Rose", "Legendary Creature — Vampire Cleric", vito8064Oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Sanguine Bond", "Enchantment", sanguineBond8064Oracle, false)
			opp.Life = 2
		}, func(g *game.Game, me, _ *game.Player) { gain8064(g, me.ID, 3) }},
		{"Exquisite Blood watches the loss", func(g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Vito, Thorn of the Dusk Rose", "Legendary Creature — Vampire Cleric", vito8064Oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Sanguine Bond", "Enchantment", sanguineBond8064Oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Exquisite Blood", "Enchantment", exquisiteBlood8064Oracle, false)
		}, func(g *game.Game, me, _ *game.Player) { gain8064(g, me.ID, 3) }},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		c.setup(g, me, opp)
		c.act(g, me, opp)
		if ch := settleTargetingPlayer(t, g, me.ID, opp.ID); ch == nil {
			t.Errorf("%s: no prompt, want one", c.name)
		} else {
			t.Logf("%s: %q", c.name, ch.TriggerOrderWhy)
		}
	}
}

// A gain in the batch that Vito and Sanguine Bond watch: Cruel
// Celebrant's drain beside their losses from an earlier gain. Since #8553
// their triggers off Celebrant's gain are read as more items of the
// batch: losses to opponents, which commute with the rest while nobody
// can reach 0.
func TestCelebrantsGainBesideVitoAndBondDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Vito, Thorn of the Dusk Rose", "Legendary Creature — Vampire Cleric", vito8064Oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Sanguine Bond", "Enchantment", sanguineBond8064Oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Cruel Celebrant", "Creature — Vampire", cruelCelebrant8064Oracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	gain8064(g, me.ID, 1)
	wipe(g, bear)
	for i := 0; i < 64; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
		}
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.PickPlayer(t, g, me.ID, opp.ID)
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatal(err)
		}
	}
	t.Fatal("the batch did not settle")
}
