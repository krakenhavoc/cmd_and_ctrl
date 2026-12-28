package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9679 (bot276): graveyard_lock.go.

// restInPeace is seat 0's Rest in Peace in hand, as the wire shows it.
func restInPeace(id string) protocol.CardView {
	c := enchantment(id, 0, "Rest in Peace", "{1}{W}")
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Exile all graveyards", Enters: true},
		{Kind: "static", Label: "Exile instead of a graveyard", StopsDeaths: &protocol.DeathStopView{Whose: "all"}},
	}
	return c
}

// deathPayoff is a creature of seat 0's with a death payoff row (Blood
// Artist, Zulaport Cutthroat).
func deathPayoff(id, name string) protocol.CardView {
	c := creature(id, 0, name, 0, 1)
	c.ManaCost = "{1}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "each opponent loses 1 life",
		Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true}}}
	return c
}

func withoutPriceGraveyardLock() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceGraveyardLock = false
	return heuristic.NewWithConfig(cfg)
}

// Seed 2760003, turn 8: orzhov-aristocrats with Blood Artist, Zulaport
// Cutthroat and Bastion of Remembrance out, four creature cards of its own
// in the graveyard and two opposing cards. The cast was +1.10.
func TestRestInPeaceSparesTheBotsOwnDeathEngine(t *testing.T) {
	rip := restInPeace(cardID(1))
	own := withGraveyard(ogre(cardID(10)), ogre(cardID(11)), ogre(cardID(12)), ogre(cardID(13)), land(cardID(14), 0))
	theirs := withGraveyard(spell(cardID(20), 1, "Withering Torment", "{2}{B}"), ogre(cardID(21)))
	board := append(manaLands(2, 0, 100), deathPayoff(cardID(30), "Blood Artist"), deathPayoff(cardID(31), "Zulaport Cutthroat"))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(rip), own), newSeat(1, theirs), newSeat(2), newSeat(3)},
		withBattlefield(board...), withTurn(8, 0, "precombat_main"))
	m := castMove(t, 0, rip.InstanceID, "Cast Rest in Peace")
	in := input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q, want pass: it exiles the bot's own graveyard and turns off its death payoffs", got)
	}
	if got := chose(t, in, decide(t, withoutPriceGraveyardLock(), in)); got != m.Label {
		t.Errorf("switch off chose %q; the test no longer shows the old cast", got)
	}
}

// Seed 2760005, turn 6: esper-control's own fifteen cards against the
// opponents' four.
func TestRestInPeaceSparesTheBotsOwnFullGraveyard(t *testing.T) {
	rip := restInPeace(cardID(1))
	var mine []protocol.CardView
	for i := 0; i < 15; i++ {
		mine = append(mine, spell(cardID(40+i), 0, "Spell", "{1}{U}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(rip), withGraveyard(mine...)),
		newSeat(1, withGraveyard(spell(cardID(20), 1, "Secure the Wastes", "{X}{W}"))),
		newSeat(2, withGraveyard(spell(cardID(21), 2, "Mind Stone", "{2}"))),
		newSeat(3, withGraveyard(ogre(cardID(22)), spell(cardID(23), 3, "Commander's Sphere", "{3}")))},
		withBattlefield(manaLands(2, 0, 100)...), withTurn(6, 0, "precombat_main"))
	m := castMove(t, 0, rip.InstanceID, "Cast Rest in Peace")
	in := input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q, want pass: fifteen own cards against four", got)
	}
}

// Against a reanimator's full graveyard, with no death payoff of its own,
// the bot still casts it, and prices it above the plain permanent.
func TestRestInPeaceExilesAReanimatorsGraveyard(t *testing.T) {
	rip := restInPeace(cardID(1))
	var theirs []protocol.CardView
	for i := 0; i < 6; i++ {
		theirs = append(theirs, ogre(cardID(20+i)))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(rip)), newSeat(1, withGraveyard(theirs...)), newSeat(2), newSeat(3)},
		withBattlefield(manaLands(2, 0, 100)...), withTurn(6, 0, "precombat_main"))
	m := castMove(t, 0, rip.InstanceID, "Cast Rest in Peace")
	in := input(0, v, passMove(0), m)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != m.Label {
		t.Errorf("chose %q, want Rest in Peace at six creature cards", got)
	}
	if on, off := rankValue(t, heuristic.New(), in, m.Label), rankValue(t, withoutPriceGraveyardLock(), in, m.Label); on <= off {
		t.Errorf("on %g, off %g: want the graveyard it exiles priced in", on, off)
	}
}

// Into empty graveyards with nothing of its own to lose, the price is as
// before: the static still answers what comes later.
func TestRestInPeaceIntoEmptyGraveyardsKeepsItsPrice(t *testing.T) {
	rip := restInPeace(cardID(1))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(rip)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(manaLands(2, 0, 100)...), withTurn(3, 0, "precombat_main"))
	m := castMove(t, 0, rip.InstanceID, "Cast Rest in Peace")
	in := input(0, v, passMove(0), m)
	if on, off := rankValue(t, heuristic.New(), in, m.Label), rankValue(t, withoutPriceGraveyardLock(), in, m.Label); on != off {
		t.Errorf("on %g, off %g: want the same price", on, off)
	}
}
