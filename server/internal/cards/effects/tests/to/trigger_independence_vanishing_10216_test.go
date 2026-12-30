package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_vanishing_10216_test.go — #10216's vanishing row:
// Deep Forest Hermit's "remove a time counter" upkeep trigger was a
// closure, so beside Ghirapur Orrery's draw (trig176 audit, 176001 T13) and
// Awakening Zone's Spawn (176006 T15) it asked "The game can't yet
// compare". It is now FootprintRemoveTimeCounterFromSource read on the
// battlefield: beside a trigger that can't touch the Hermit it opens no
// prompt, and where its last counter goes, or the check can't read the
// other trigger, it still asks.

// v10216Hermit makes the Hermit a 1/1 creature with n time counters.
func v10216Hermit(n int) func(*testing.T, *game.Game, *game.Player) {
	return v10216Vanisher("Deep Forest Hermit", "Creature — Elf Druid", n)
}

// v10216Vanisher makes the named permanent a 1/1 creature with n time
// counters.
func v10216Vanisher(name, typeLine string, n int) func(*testing.T, *game.Game, *game.Player) {
	return func(_ *testing.T, g *game.Game, _ *game.Player) {
		u9494Set(g, u9494ID(g, name), func(c *game.Card) {
			c.TypeLine, c.Power, c.Toughness = typeLine, 1, 1
			if c.Counters == nil {
				c.Counters = map[string]int{}
			}
			c.Counters[game.CounterTime] = n
		})
	}
}

func TestVanishingAsksOnlyWhereItsCountersCanShow(t *testing.T) {
	hermit := u9494Row(effectstest.OracleByName("Deep Forest Hermit"))
	three, two := v10216Hermit(3), v10216Hermit(2)
	u9494Check(t, map[string]u9494Board{
		"Ghirapur Orrery":  hermit(effectstest.OracleByName("Ghirapur Orrery")).with(three),
		"Awakening Zone":   hermit(effectstest.OracleByName("Awakening Zone")).with(two),
		"a life gain":      hermit(u9494Life).with(three),
		"a draw":           hermit(u9494Draw).with(two),
		"a creature token": hermit(u9494Spirit).with(three),
		"a Treasure":       hermit(u9494Rock).with(two),
	}, map[string]u9494Asks{
		// Its last counter triggers the sacrifice, which resolves
		// before the other trigger.
		"a life gain, at its last counter": {b: hermit(u9494Life).with(v10216Hermit(1))},
		"a permanent linked to it": {b: hermit(u9494Life).with(func(t *testing.T, g *game.Game, me *game.Player) {
			three(t, g, me)
			k9493Linked("Deep Forest Hermit")(t, g, me)
		})},
		"a counter on each creature": {b: hermit(u9494Team).with(three)},
		// Tidewalker's power and toughness are its time counters, a
		// static that doesn't declare ReadsCreaturesOnly.
		"Tidewalker's own size": {b: u9494Row(effectstest.OracleByName("Tidewalker"))(u9494Life).with(
			v10216Vanisher("Tidewalker", "Creature — Elemental", 3))},
		"a trigger the check can't read": {b: hermit(u9494Closure).with(three)},
	})
}
