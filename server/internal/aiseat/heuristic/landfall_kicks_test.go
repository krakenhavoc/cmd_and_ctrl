package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_kicks_test.go is #7995's second row in small,
// Config.LandfallSpendCountsKicks: Mountains, one more to play, a landfall
// mana payoff at two mana, a four-drop with a kicker, a plain four-drop and
// a one-drop. Unkicked the two four-drops fill the land-first turn (8) and
// the payoff first spends 7. Kicked for two more, payoff first spends
// 2 + 6 + 1 = 9.

// kickBody is a {3}{R} creature with one optional cost, which makes a
// size/size token a payment, or nothing at size 0.
func kickBody(key, mana string, times, size int) protocol.CardView {
	c := creature(cardID(40), 0, "Kicked Body", 3, 3)
	c.TypeLine, c.ManaCost = "Creature — Elemental", "{3}{R}"
	c.OptionalCosts = []protocol.OptionalCostView{{Index: 0, Key: key, Label: key + " " + mana, ManaCost: mana, MaxTimes: times}}
	if size > 0 {
		c.Purpose = &protocol.PurposeView{KickedEach: times > 1, Kicked: &protocol.PurposeView{
			Tokens: 1, CreatureTokens: 1, CreatureTokenPower: size, CreatureTokenToughness: size,
		}}
	}
	return c
}

// kickTurn is the window, with the kicked casts of body that `lands` pays for
// on offer beside the plain ones.
func kickTurn(t *testing.T, lands int, body protocol.CardView, others ...protocol.CardView) aiseat.Input {
	t.Helper()
	cobra := creature(cardID(41), 0, "Mana Snake", 2, 1)
	cobra.TypeLine, cobra.ManaCost = "Creature — Snake", "{1}{R}"
	cobra = withLandfallPayoff(cobra, protocol.LandfallPayoffView{Mana: 1})
	in := payoffBeforeLand(t, lands, cobra, append([]protocol.CardView{body}, others...)...)
	for _, oc := range body.OptionalCosts {
		if strings.Contains(oc.ManaCost, "W") {
			// The Mountains don't pay it, so the engine doesn't offer it.
			continue
		}
		for n := 1; n <= min(oc.MaxTimes, 3); n++ {
			cost := body.ManaCost + strings.Repeat(oc.ManaCost, n)
			if manaValueOf(protocol.CardView{ManaCost: cost}) > lands {
				break
			}
			in.Moves = append(in.Moves, kickedCast(t, body.InstanceID, "Cast "+body.Name+" kicked", n, cost))
		}
	}
	return in
}

func plainCreature(id int, name, cost string, size int) protocol.CardView {
	c := creature(cardID(id), 0, name, size, size)
	c.TypeLine, c.ManaCost = "Creature — Elf", cost
	return c
}

func TestLandfallSpendCountsKicks7995(t *testing.T) {
	const snake, land = "Cast Mana Snake", "Play Mountain"
	whisperer, elves := plainCreature(42, "Four Drop", "{2}{R}{R}", 2), plainCreature(43, "One Drop", "{R}", 1)
	noKicker := kickBody("kicker", "{2}", 1, 2)
	noKicker.OptionalCosts = nil
	life := kickBody("kicker", "{2}", 1, 2)
	life.OptionalCosts[0].PayLife = 2
	for name, tc := range map[string]struct {
		lands   int
		body    protocol.CardView
		others  []protocol.CardView
		on, off string
	}{
		"single kicker": {7, kickBody("kicker", "{2}", 1, 2), []protocol.CardView{whisperer, elves}, snake, land},
		// {3}{R} with {1} twice is the same six mana.
		"multikicker paid twice": {7, kickBody("multikicker", "{1}", 20, 1), []protocol.CardView{whisperer, elves}, snake, land},
		// Not on offer yet: only the landfall mana makes the white.
		"a colour the landfall mana pays": {7, kickBody("kicker", "{1}{W}", 1, 2), []protocol.CardView{whisperer, elves}, snake, land},
		"a colour nothing pays":           {7, kickBody("kicker", "{W}{W}", 1, 2), []protocol.CardView{whisperer, elves}, land, land},
		"a kick that does nothing":        {7, kickBody("kicker", "{2}", 1, 0), []protocol.CardView{whisperer, elves}, land, land},
		"no kicker":                       {7, noKicker, []protocol.CardView{whisperer, elves}, land, land},
		"a kicker that costs life":        {7, life, []protocol.CardView{whisperer, elves}, land, land},
	} {
		t.Run(name, func(t *testing.T) {
			in := kickTurn(t, tc.lands, tc.body, tc.others...)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); !strings.HasPrefix(got, tc.on) {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, tc.on)
			}
			d = decide(t, withConfig(func(c *heuristic.Config) { c.LandfallSpendCountsKicks = false }), in)
			if got := chose(t, in, d); !strings.HasPrefix(got, tc.off) {
				t.Errorf("switch off: chose %q (%s), want %q", got, d.Reason, tc.off)
			}
		})
	}
}

// Six lands: the seventh pays for the kicked body (4 + 3) whole, where the
// landfall payoff first (its own landfall makes no mana) leaves only the
// plain one: 7 with the land first, 6 with the payoff.
func TestLandfallSpendKeepsTheLandFirstForItsKick7995(t *testing.T) {
	furnace := landfallEnchantment()
	furnace.ManaCost = "{1}{R}"
	in := payoffBeforeLand(t, 6, furnace, kickBody("kicker", "{3}", 1, 3))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Play Mountain" {
		t.Errorf("chose %q (%s), want the land that pays for the kick", got, d.Reason)
	}
	d = decide(t, withConfig(func(c *heuristic.Config) { c.LandfallSpendCountsKicks = false }), in)
	if got := chose(t, in, d); got != "Cast Landfall Furnace" {
		t.Errorf("switch off: chose %q (%s), want the payoff first as before", got, d.Reason)
	}
}

// The payoff's own kick is charged: kicked (5) it strands the four-drop that
// goes beside it unkicked, so it goes before the land unkicked.
func TestLandfallSpendChargesThePayoffsOwnKick7995(t *testing.T) {
	payoff := withLandfallPayoff(kickBody("kicker", "{3}", 1, 1), protocol.LandfallPayoffView{DamageEachOpponent: 1})
	payoff.ManaCost = "{1}{R}"
	in := payoffBeforeLand(t, 6, payoff, plainCreature(42, "Four Drop", "{2}{R}{R}", 5))
	in.Moves = append(in.Moves, kickedCast(t, payoff.InstanceID, "Cast Kicked Body kicked", 1, "{1}{R}{3}"))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Kicked Body" {
		t.Errorf("chose %q (%s), want the payoff unkicked", got, d.Reason)
	}
	d = decide(t, withConfig(func(c *heuristic.Config) { c.LandfallSpendCountsKicks = false }), in)
	if got := chose(t, in, d); got != "Cast Kicked Body kicked" {
		t.Errorf("switch off: chose %q (%s), want the kicked cast read at its printed cost", got, d.Reason)
	}
}
