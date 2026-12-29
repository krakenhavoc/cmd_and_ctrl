package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_keyword_upkeeps_9493_test.go — #9493: the keyword
// upkeeps of the #9311 audit (cumulative upkeep, fading, echo) beside one
// other upkeep trigger, on #9494's table. Each asked "The game can't yet
// compare" on develop; where the order can't matter they open no prompt,
// and where it can they still ask.

// k9493Linked puts a Saproling made by the named permanent on me's side,
// linked to it as Saproling Burst's are (CR 607.1d).
func k9493Linked(name string) func(*testing.T, *game.Game, *game.Player) {
	return func(_ *testing.T, g *game.Game, me *game.Player) {
		id := u9494ID(g, name)
		g.WithWriteLock(func() {
			var epoch int
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					epoch = g.Battlefield.Cards[i].ObjectEpoch
				}
			}
			g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{InstanceID: uuid.New(), Name: "Saproling",
				TypeLine: "Token Creature — Saproling", Power: 7, Toughness: 7, Owner: me.ID, Controller: me.ID,
				CreatedWith: game.PermissionCardRef{ID: id, Epoch: epoch}})
		})
	}
}

// k9493Counters sets the named permanent's counters of one kind.
func k9493Counters(name, kind string, n int) func(*testing.T, *game.Game, *game.Player) {
	return func(_ *testing.T, g *game.Game, _ *game.Player) {
		u9494Set(g, u9494ID(g, name), func(c *game.Card) {
			if c.Counters == nil {
				c.Counters = map[string]int{}
			}
			c.Counters[kind] = n
		})
	}
}

func TestCumulativeUpkeepAsksOnlyWhereTheOrderCanShow(t *testing.T) {
	remora := u9494Row(effectstest.OracleByName("Mystic Remora"))
	u9494Check(t, map[string]u9494Board{
		"a life gain":                   remora(u9494Life),
		"a drain":                       remora(u9494Drain),
		"a counter on each creature":    remora(u9494Team),
		"damage to each other creature": remora(effectstest.OracleByName("Cinder Giant")),
		"three age counters already":    remora(u9494Life).with(k9493Counters("Mystic Remora", game.CounterAge, 3)),
	}, map[string]u9494Asks{
		// #7821: a card shown first can change the answer.
		"a draw": {b: remora(u9494Draw)},
		// #8508: a payment beside another from the same mana, or beside
		// a permanent entering under its payer.
		"a mana payment":                 {b: remora(u9494Pay)},
		"a Treasure":                     {b: remora(u9494Rock)},
		"a creature token":               {b: remora(u9494Spirit)},
		"its own exit":                   {b: remora(u9494Destroy).at("Mystic Remora")},
		"a trigger the check can't read": {b: remora(u9494Closure)},
		// Fyndhorn Pollen's "All creatures get -1/-0" leaves with it.
		"Fyndhorn Pollen's static": {b: u9494Row(effectstest.OracleByName("Fyndhorn Pollen"))(u9494Life)},
	})
}

func TestFadingAsksOnlyWhereItsCountersCanBeRead(t *testing.T) {
	burst := u9494Row(effectstest.OracleByName("Saproling Burst"))
	seven := k9493Counters("Saproling Burst", game.CounterFade, 7)
	none := k9493Counters("Saproling Burst", game.CounterFade, 0)
	u9494Check(t, map[string]u9494Board{
		"a life gain":      burst(u9494Life).with(seven),
		"a draw":           burst(u9494Draw).with(seven),
		"a scry":           burst(u9494Scry).with(seven),
		"a creature token": burst(u9494Spirit).with(seven),
		"a Treasure":       burst(u9494Rock).with(seven),
		"a mana payment":   burst(u9494Pay).with(seven),
	}, map[string]u9494Asks{
		// With no fade counter it is sacrificed, and its own "leaves the
		// battlefield" row watches that.
		"its last upkeep": {b: burst(u9494Life).with(none)},
		// The second done-when of #9493: its Saprolings' size is its
		// fade counters.
		"a counter on its Saproling": {b: burst(u9494Team).with(func(t *testing.T, g *game.Game, me *game.Player) {
			seven(t, g, me)
			k9493Linked("Saproling Burst")(t, g, me)
		})},
		"a life gain, with its Saproling out": {b: burst(u9494Life).with(func(t *testing.T, g *game.Game, me *game.Player) {
			seven(t, g, me)
			k9493Linked("Saproling Burst")(t, g, me)
		})},
		"a trigger the check can't read": {b: burst(u9494Closure).with(seven)},
	})
}

func TestEchoAsksOnlyWhereTheOrderCanShow(t *testing.T) {
	gargoyle := u9494Row(effectstest.OracleByName("Basalt Gargoyle"))
	creature := func(_ *testing.T, g *game.Game, _ *game.Player) {
		u9494Set(g, u9494ID(g, "Basalt Gargoyle"), func(c *game.Card) {
			c.TypeLine, c.Power, c.Toughness = "Creature — Gargoyle", 3, 2
		})
	}
	u9494Check(t, map[string]u9494Board{
		"a life gain": gargoyle(u9494Life).with(creature),
		"a drain":     gargoyle(u9494Drain).with(creature),
	}, map[string]u9494Asks{
		"a creature token":               {b: gargoyle(u9494Spirit).with(creature)},
		"a draw":                         {b: gargoyle(u9494Draw).with(creature)},
		"a mana payment":                 {b: gargoyle(u9494Pay).with(creature)},
		"a Treasure":                     {b: gargoyle(u9494Rock).with(creature)},
		"a counter on it":                {b: gargoyle(u9494Team).with(creature)},
		"its own exit":                   {b: gargoyle(u9494Destroy).at("Basalt Gargoyle").with(creature)},
		"a trigger the check can't read": {b: gargoyle(u9494Closure).with(creature)},
	})
}
