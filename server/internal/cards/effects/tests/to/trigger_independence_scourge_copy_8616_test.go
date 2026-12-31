package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_scourge_copy_8616_test.go — #8616: Salinae's copy of
// Scourge of Fleets asked beside Arixmethes' slumber counter, because the
// copy's "When this creature enters" bounce was a closure. It is now a step
// the check reads (FootprintBounceOpponentsCreaturesByIslands): it counts
// the Islands its controller controls and returns opponents' creatures, and
// Arixmethes' counter touches neither while a counter stays on it.

const t8616ScourgeOracle = "57308fc8-8915-4211-a5fd-9363caea9ab9"

func TestSalinaesCopyOfScourgeOfFleetsBesideArixmethesDoesNotAsk(t *testing.T) {
	g, me, arix := t8616SalinaeAndArixmethes(t, 4)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", effectstest.OracleByName("Island"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", effectstest.OracleByName("Island"), false)
	small := effectstest.PushVanillaCreature(g, opp.ID, "Probe Squirrel", 1, 1)
	big := effectstest.PushVanillaCreature(g, opp.ID, "Probe Giant", 5, 5)
	t61CastCreature(t, g, "Scourge of Fleets", "Creature — Kraken", t8616ScourgeOracle)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("Salinae's copy of Scourge of Fleets beside Arixmethes asked: %q", ch.TriggerOrderWhy)
	}
	if cards, tokens := t8616Named(g, "Scourge of Fleets"); cards != 1 || tokens != 1 {
		t.Errorf("%d Scourge of Fleets and %d copies, want one each", cards, tokens)
	}
	if got := effectstest.CardByID(g, arix).Counters["slumber"]; got != 3 {
		t.Errorf("%d slumber counters, want 3", got)
	}
	onField := func(id any) bool {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				return true
			}
		}
		return false
	}
	if onField(small) {
		t.Error("the opponent's 1/1 is still on the battlefield: the copy's bounce didn't happen")
	}
	if !onField(big) {
		t.Error("the opponent's 5/5 left: toughness 5 is more than the two Islands")
	}
}

// Where the order can change what returns, the prompt stays.
func TestSalinaesCopyOfScourgeOfFleetsStillAsksWhereItMatters(t *testing.T) {
	parallelUnlessRace(t)
	for name, c := range map[string]struct {
		counters int
		board    func(t *testing.T, g *game.Game, me *game.Player)
	}{
		// The last counter makes Arixmethes a creature, before or after
		// the token enters.
		"the last slumber counter": {counters: 1},
		// Arixmethes stays a land, and Stormtide Leviathan makes every land
		// an Island: whether it is a land as Scourge counts is the order.
		"a static that makes lands Islands": {counters: 1, board: func(t *testing.T, g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Stormtide Leviathan", "Creature — Leviathan", effectstest.OracleByName("Stormtide Leviathan"), false)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			g, me, _ := t8616SalinaeAndArixmethes(t, c.counters)
			if c.board != nil {
				c.board(t, g, me)
			}
			effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", effectstest.OracleByName("Island"), false)
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			effectstest.PushVanillaCreature(g, opp.ID, "Probe Squirrel", 1, 1)
			t61CastCreature(t, g, "Scourge of Fleets", "Creature — Kraken", t8616ScourgeOracle)
			if effectstest.SettleUntilOrderPrompt(t, g) == nil {
				t.Error("no order prompt")
			}
		})
	}
}
