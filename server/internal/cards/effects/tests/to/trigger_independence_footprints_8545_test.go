package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_footprints_8545_test.go — #8545: Witty
// Roastmaster's alliance ping and Old Gnawbone's "create that many
// Treasures" declare footprints, so a batch they share with other
// described triggers goes on with no prompt where the order can't show.

const (
	wittyRoastmasterOracle = "34edbf1b-0826-49f1-a04d-15cc8c543b22"
	oldGnawboneOracle      = "dff3f4c7-f792-4ca3-9b0a-0738e70664d9"
)

func TestWittyRoastmasterAndOldGnawboneDeclareFootprints(t *testing.T) {
	rows := game.CatalogTriggers(wittyRoastmasterOracle)
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintDamageEachOpponent || rows[0].Footprint[0].N != 1 {
		t.Errorf("Witty Roastmaster: rows %+v, want 1 damage to each opponent", rows)
	}
	rows = game.CatalogTriggers(oldGnawboneOracle)
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintCreateToken || !rows[0].Footprint[0].AmountFromItem {
		t.Errorf("Old Gnawbone: rows %+v, want Treasures counted off the item", rows)
	}
}

// The issue's 11401202 t6–t7: Witty Roastmaster's ping beside Purphoros's
// 2 damage to each opponent, as one creature enters. Both are fixed
// damage to each opponent.
func TestWittyRoastmasterBesidePurphorosDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Witty Roastmaster", "Creature — Devil Citizen", wittyRoastmasterOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", t65PurphorosOracle, false)
	lives := map[int]int{}
	for i, p := range g.Seats {
		lives[i] = p.Life
	}
	soldierEnters(t, g, me.ID)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for i, p := range g.Seats {
		want := lives[i] - 3
		if p.ID == me.ID {
			want = lives[i]
		}
		if p.Life != want {
			t.Errorf("seat %d: life %d → %d, want %d", i, lives[i], p.Life, want)
		}
	}
}

// Old Gnawbone's Treasures beside Sword of Body and Mind's Wolf and mill,
// from one creature's combat damage: tokens and a mill of the damaged
// player, which commute.
func TestOldGnawboneBesideSwordOfBodyAndMindDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Old Gnawbone", "Legendary Creature — Dragon", oldGnawboneOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	sword := effectstest.PushCatalogPermanent(g, me.ID, "Sword of Body and Mind", "Artifact — Equipment", effectstest.SwordBodyMindOracle, false)
	effectstest.AttachForTest(t, g, sword, bear)
	treasures := treasuresOf(g, me.ID)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 3)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := treasuresOf(g, me.ID) - treasures; got != 3 {
		t.Errorf("%d Treasures, want 3", got)
	}
}

// An Old Gnawbone item put on a stack before its row froze the count
// carries no Params.Amount; restored, it still makes as many Treasures as
// its event dealt damage (snapshots are additive, #522).
func TestOldGnawboneItemWithoutAFrozenAmountReadsItsEvent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := effectstest.PushCatalogPermanent(g, me.ID, "Old Gnawbone", "Legendary Creature — Dragon", oldGnawboneOracle, false)
	treasures := treasuresOf(g, me.ID)
	g.WithWriteLock(func() {
		var source *game.Card
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == src {
				source = &g.Battlefield.Cards[i]
			}
		}
		item := game.NewTriggeredItem(source, "Old Gnawbone — create that many Treasures")
		item.Trigger = &game.TriggerContext{Event: game.Event{Kind: game.EventDealDamage, Amount: 2, Combat: true}}
		if err := (effects.CreateTokensForItemAmount{Template: effects.TreasureToken(), OrEventAmount: true}).Apply(effects.NewContext(g, item)); err != nil {
			t.Fatal(err)
		}
	})
	if got := treasuresOf(g, me.ID) - treasures; got != 2 {
		t.Errorf("%d Treasures, want 2", got)
	}
}

const gontiCannyAcquisitorOracle = "7923ef4a-b1be-4f6a-b17b-4eab101390de"

func TestGontiAndTheBandanaDeclareFootprints(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Gonti, Canny Acquisitor", gontiCannyAcquisitorOracle},
		{"Dream-Thief's Bandana", "3c958b5f-680b-45fc-8c3d-27b23677436e"},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintDamagedPlayerExilesTop {
			t.Errorf("%s: rows %+v, want the damaged player's top card exiled", c.name, rows)
		}
	}
}

// gontiBoard is Gonti and a Bear under me, with what the case adds, and
// a library for the opponent the Bear hits.
func gontiBoard(t *testing.T, g *game.Game, me, opp *game.Player) (bear uuid.UUID) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Gonti, Canny Acquisitor", "Legendary Creature — Aetherborn Assassin", gontiCannyAcquisitorOracle, false)
	for i := 0; i < 12; i++ {
		effectstest.B02TopOfLibrary(opp, "Library Bear", "Creature — Bear")
	}
	return effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
}

// Gonti's exile reads only the damaged player's library; Old Gnawbone's
// Treasures touch none of it.
func TestGontiBesideOldGnawboneDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := gontiBoard(t, g, me, opp)
	effectstest.PushCatalogPermanent(g, me.ID, "Old Gnawbone", "Legendary Creature — Dragon", oldGnawboneOracle, false)
	library := opp.Library.Size()
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Library.Size() != library-1 {
		t.Errorf("the opponent's library %d → %d, want one card exiled", library, opp.Library.Size())
	}
}

// Sword of Body and Mind mills the same library Gonti exiles the top of:
// which card Gonti gets depends on the order.
func TestGontiBesideAMillOfTheSameLibraryAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := gontiBoard(t, g, me, opp)
	sword := effectstest.PushCatalogPermanent(g, me.ID, "Sword of Body and Mind", "Artifact — Equipment", effectstest.SwordBodyMindOracle, false)
	effectstest.AttachForTest(t, g, sword, bear)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a mill of the library Gonti exiles from must keep the prompt")
	}
}
