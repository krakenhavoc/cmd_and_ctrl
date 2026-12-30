package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_token_own_death_8409_test.go — #8409: a token
// whose only triggered ability is its own "when this token dies" (the
// Pest's "you gain 1 life", Mitotic Slime's Oozes) is inert as it
// enters, since entering can't fire it. Its maker's row is described,
// so Sedgemoor Witch's magecraft beside Guttersnipe, or a wipe over
// Mitotic Slime and Blood Artist, no longer asks for an order. The
// token's death rows are a token watch (#3013): an item after its maker
// that makes a permanent leave still makes the batch ask.

// The six token templates the catalog's triggered rows make that carry
// only a self-dies row. Each row is effects.WhenThisDies's: Dies, and a
// watch of leaving the battlefield alone.
func TestSelfDiesTokenTemplatesCarryOnlyTheirOwnDeath(t *testing.T) {
	for _, key := range []string{"token:pest", "token:ooze-dies-two-1-1-oozes", "token:devil", "token:fish", "token:dragon-egg"} {
		rows := game.CatalogTriggers(key)
		if len(rows) == 0 {
			t.Errorf("%s: no triggered row", key)
			continue
		}
		for i, r := range rows {
			if !r.Dies || len(r.Watches) != 1 || r.Watches[0] != game.EventLTB {
				t.Errorf("%s row %d: Dies %v, watches %v; want a self-dies row watching ltb alone", key, i, r.Dies, r.Watches)
			}
		}
	}
}

func boltAnOpponent(t *testing.T, g *game.Game, opp *game.Player) {
	t.Helper()
	o := effectstest.OracleByName("Lightning Bolt")
	if o == "" {
		t.Fatal("no catalog row for Lightning Bolt")
	}
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", o, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
}

// The issue's first board: magecraft's Pest beside Guttersnipe's damage.
// Neither can change the other: one Pest, and the opponent loses 3 and 2.
func TestSedgemoorWitchBesideGuttersnipeDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Sedgemoor Witch", "Creature — Human Warlock")
	pushByName(t, g, me, "Guttersnipe", "Creature — Goblin Shaman")
	life := opp.Life
	boltAnOpponent(t, g, opp)
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if got := effectstest.CountOnBattlefield(g, "Pest", me.ID); got != 1 {
		t.Errorf("%d Pests, want 1", got)
	}
	if opp.Life != life-5 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-5)
	}
}

// Beside Young Pyromancer: two token makers, a Pest and an Elemental.
func TestSedgemoorWitchBesideYoungPyromancerDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Sedgemoor Witch", "Creature — Human Warlock")
	pushByName(t, g, me, "Young Pyromancer", "Creature — Human Shaman")
	boltAnOpponent(t, g, opp)
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d trigger-order prompts, want none", orders)
	}
	if p, e := effectstest.CountOnBattlefield(g, "Pest", me.ID), effectstest.CountOnBattlefield(g, "Elemental", me.ID); p != 1 || e != 1 {
		t.Errorf("%d Pests and %d Elementals, want 1 and 1", p, e)
	}
}

// The issue's second board: Wrath of God over Mitotic Slime and Blood
// Artist. The Oozes and the drains can't change one another.
func TestAWipeOverMitoticSlimeAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Mitotic Slime", "Creature — Ooze")
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	if ch := wrath(t, g); ch != nil {
		t.Fatalf("an order prompt: %q", ch.TriggerOrderWhy)
	}
	if got := effectstest.CountOnBattlefield(g, "Ooze", me.ID); got != 2 {
		t.Errorf("%d Oozes, want 2", got)
	}
}

// The order still shows beside an entry watcher: Soul's Attendant's "you
// may" for the Pest is put on the stack only if the Witch's row resolves
// first. (Soul Warden's fixed gain for it commutes with the batch, #9791.)
func TestSedgemoorWitchBesideAnEntryWatcherStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Sedgemoor Witch", "Creature — Human Warlock")
	pushByName(t, g, me, "Guttersnipe", "Creature — Goblin Shaman")
	pushByName(t, g, me, "Soul's Attendant", "Creature — Human Cleric")
	boltAnOpponent(t, g, opp)
	if orders, _ := settleSayingYes(t, g); orders == 0 {
		t.Error("Sedgemoor Witch beside Guttersnipe and Soul's Attendant did not ask")
	}
}

// And under Cathars' Crusade, which watches the Oozes entering: its
// triggers go on the stack between the batch's items, so the reactor
// rule still asks.
func TestAWipeOverMitoticSlimeUnderCatharsCrusadeStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Mitotic Slime", "Creature — Ooze")
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle, false)
	if ch := wrath(t, g); ch == nil {
		t.Error("a wipe over Mitotic Slime and Blood Artist under Cathars' Crusade did not ask")
	}
}
