package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_offspring_8539_test.go — #8539: an offspring row
// ("when this creature enters, if its offspring cost was paid, create a
// 1/1 token copy of it") on a permanent already in play has made its
// entry, like "When this enters" (#7813), so it reacts to no other entry.

const steelburrChampionOracle = "d1f3d5ca-cb17-400f-8ed9-3b9a4f151b62"

// The issue's repro (8080109 from turn 16): Falkenrath Noble's drains and
// Pitiless Plunderer's Treasures with Steelburr Champion on the
// battlefield, for one and two deaths at once.
func TestOffspringRowInPlayIsNotAReactor(t *testing.T) {
	for deaths := 1; deaths <= 2; deaths++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, me.ID, "Falkenrath Noble", "Creature — Vampire Noble", effectstest.FalkenrathNobleOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Steelburr Champion", "Creature — Mouse Soldier", steelburrChampionOracle, false)
		ids := bears8539(g, me.ID, deaths)
		life, oppLife, treasures := me.Life, opp.Life, treasuresOf(g, me.ID)

		wipe(g, ids...)
		if ch := settleTargetingPlayer(t, g, me.ID, opp.ID); ch != nil {
			t.Fatalf("%d deaths: asked for an order: %q", deaths, ch.TriggerOrderWhy)
		}
		if got := treasuresOf(g, me.ID) - treasures; got != deaths {
			t.Errorf("%d deaths: %d Treasures", deaths, got)
		}
		if me.Life-life != deaths || oppLife-opp.Life != deaths {
			t.Errorf("%d deaths: I gained %d and the opponent lost %d", deaths, me.Life-life, oppLife-opp.Life)
		}
	}
}

// A permanent that really watches the Treasure entering keeps the prompt
// beside the Champion: Quicksmith Genius's "you may" loot. (Reckless
// Fireweaver's fixed ping for it commutes with the batch, #9791.)
func TestOffspringRowInPlayStillAsksBesideARealReactor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Falkenrath Noble", "Creature — Vampire Noble", effectstest.FalkenrathNobleOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Steelburr Champion", "Creature — Mouse Soldier", steelburrChampionOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Quicksmith Genius", "Creature — Human Artificer", quicksmithGenius, false)
	wipe(g, bears8539(g, me.ID, 1)...)
	if ch := settleTargetingPlayer(t, g, me.ID, opp.ID); ch == nil {
		t.Fatal("Quicksmith Genius watches the Treasure entering: the order must be asked")
	}
}

// bears8539 puts n vanilla Bears onto the battlefield under owner.
func bears8539(g *game.Game, owner uuid.UUID, n int) []uuid.UUID {
	ids := make([]uuid.UUID, n)
	for i := range ids {
		ids[i] = effectstest.PushCatalogPermanent(g, owner, "Bear", "Creature — Bear", "", false)
	}
	return ids
}
