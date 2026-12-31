package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_life_upkeeps_9493_test.go — #9493: the cumulative
// upkeeps that pay life (Morinfen, Gallowbraid, Inner Sanctum, Glacial
// Chasm, Dystopia) beside one other upkeep trigger, on #9494's table. Each
// asked "The game can't yet compare" on develop; where the order can't
// matter they open no prompt, and where it can they still ask.

func TestLifeCumulativeUpkeepAsksOnlyWhereTheOrderCanShow(t *testing.T) {
	parallelUnlessRace(t)
	morinfen := u9494Row(effectstest.OracleByName("Morinfen"))
	sanctum := u9494Row(effectstest.OracleByName("Inner Sanctum"))
	u9494Check(t, map[string]u9494Board{
		"a drain":                       morinfen(u9494Drain),
		"a counter on each creature":    morinfen(u9494Team),
		"damage to each other creature": morinfen(effectstest.OracleByName("Cinder Giant")),
		"a creature token":              morinfen(u9494Spirit),
		"a Treasure":                    morinfen(u9494Rock),
		"three age counters already":    morinfen(u9494Drain).with(k9493Counters("Morinfen", game.CounterAge, 3)),
	}, map[string]u9494Asks{
		// CR 119.4: what its controller has decides whether they can pay.
		"a life gain": {b: morinfen(u9494Life)},
		// Two payments from one life total.
		"another life payment": {b: morinfen(effectstest.OracleByName("Gallowbraid"))},
		// #7821: a card shown first can change the answer.
		"a draw":                         {b: morinfen(u9494Draw)},
		"its own exit":                   {b: morinfen(u9494Destroy).at("Morinfen")},
		"a trigger the check can't read": {b: morinfen(u9494Closure)},
		// Another "you may" of the same player: its answer is something
		// they know before they answer this one.
		"a mana payment":           {b: morinfen(u9494Pay)},
		"a mana cumulative upkeep": {b: morinfen(effectstest.OracleByName("Mystic Remora"))},
		// Inner Sanctum's prevention leaves with it on a decline, as
		// Fyndhorn Pollen's static does.
		"Inner Sanctum's prevention": {b: sanctum(u9494Drain)},
		// Dystopia's own edict is a choice its controller makes.
		"Dystopia's edict": {b: u9494Row(effectstest.OracleByName("Dystopia"))()},
	})
}

// A life payment the player can afford only after a life gain: the two
// orders can end differently (CR 119.4), so the batch has to ask.
func TestLifeCumulativeUpkeepBesideALifeGainCanDiffer(t *testing.T) {
	low := func(_ *testing.T, g *game.Game, me *game.Player) {
		g.WithWriteLock(func() { me.Life = 3 })
		k9493Counters("Morinfen", game.CounterAge, 4)(t, g, me)
	}
	b := u9494Row(effectstest.OracleByName("Morinfen"))(u9494Life).with(low)
	if asked, _ := u9494Play(t, b, ""); !asked {
		t.Fatal("no trigger-order prompt opened")
	}
}
