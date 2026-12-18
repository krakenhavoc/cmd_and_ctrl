package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_drain_test.go — #6610's aristocrats window: death drains, a
// free sacrifice outlet and Teysa's doubling make a kill; #6595: a drain
// and Sanguine Bond are priced by the deaths they expect.

func noDeathDrains() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.DeathDrains = false
	return heuristic.NewWithConfig(cfg)
}

// drainer is a creature whose death_payoff row drains: each opponent
// loses each, or a target player target, and the bot gains 1.
func drainer(id string, controller int, name string, each, target int, opts ...cardOpt) protocol.CardView {
	c := creature(id, controller, name, 0, 1, opts...)
	c.ManaCost = "{1}{B}"
	pp := &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: each, LifeGain: 1}
	if target > 0 {
		pp.Targets = &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: target}}
	}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "drain", Purpose: pp}}
	return c
}

// feeder is a Carrion Feeder: "Sacrifice a creature: put a +1/+1
// counter on this creature", free.
func feeder(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := creature(id, controller, "Carrion Feeder", 1, 1, opts...)
	c.ManaCost = "{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: put a +1/+1 counter on this creature",
		SacrificeOutlet: true}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, SacrificeLabel: "a creature"}}
	return c
}

// teysa is Teysa Karlov: each death trigger triggers an additional time.
func teysa(id string, opts ...cardOpt) protocol.CardView {
	c := creature(id, 0, "Teysa Karlov", 2, 4, opts...)
	c.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	return c
}

// The judged window's shape (judged-ebe19919-1539-s0): Teysa and two
// sick creatures on the battlefield, Zulaport Cutthroat, Blood Artist
// and Carrion Feeder in hand, a seat at 9 that the attack cannot reach.
// Cast the three and sacrifice: 8 to each opponent and 6 to the target,
// so the seat dies. A value spell is priced higher than any one piece.
func TestDeathDrainsAndAFreeOutletMakeTheKill(t *testing.T) {
	zul := drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0)
	artist := drainer(cardID(2), 0, "Blood Artist", 0, 1)
	feed := feeder(cardID(3), 0)
	sorin := spell(cardID(4), 0, "Sorin, Lord of Innistrad", "{2}{W}{B}")
	sorin.TypeLine = "Legendary Planeswalker — Sorin"
	sorin.StartingLoyalty = 3
	board := append(swamps(7, 40), teysa(cardID(30), sick()),
		creature(cardID(31), 0, "Doomed Traveler", 1, 1, sick()), creature(cardID(32), 0, "Mirkwood Bats", 2, 3, sick()))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(zul, artist, feed, sorin)), newSeat(1, withLife(9)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(4), "Cast Sorin, Lord of Innistrad"),
		castMove(t, 0, cardID(1), "Cast Zulaport Cutthroat"),
		castMove(t, 0, cardID(2), "Cast Blood Artist"),
		castMove(t, 0, cardID(3), "Cast Carrion Feeder"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i < 2 {
		t.Fatalf("cast %q (%s), want a piece of the drain line", moves[i].Label, why)
	}
	if !strings.Contains(why, "lethal line") {
		t.Errorf("reason %q does not name the line", why)
	}
	if i, why := decideOn(t, noDeathDrains(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("without DeathDrains the bot saw a line: %q (%s)", moves[i].Label, why)
	}
	// Without the outlet nothing dies, so there is no line.
	v2 := newView([]protocol.PlayerView{newSeat(0, withHand(zul, artist, sorin)), newSeat(1, withLife(9)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	if i, why := decideOn(t, heuristic.New(), v2, moves[:4]...); strings.Contains(why, "lethal line") {
		t.Errorf("with no outlet the bot saw a line: %q (%s)", moves[i].Label, why)
	}
}

// Once the board drains a seat out, the outlet is used, on the cheapest
// fodder first: never a payoff, the doubler or the outlet itself while a
// token is left.
func TestDrainSacrificeFeedsTheCheapestFodder(t *testing.T) {
	token := creature(cardID(5), 0, "Spirit", 1, 1)
	token.IsToken = true
	board := append(swamps(2, 40), teysa(cardID(30)), feeder(cardID(3), 0),
		drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0), drainer(cardID(2), 0, "Blood Artist", 0, 1),
		creature(cardID(6), 0, "Big Angel", 5, 5, sick()), token)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(8)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Big Angel", cardID(6)),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Zulaport Cutthroat", cardID(1)),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Teysa Karlov", cardID(30)),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Spirit", cardID(5)),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 4 {
		t.Fatalf("chose %q (%s), want the Spirit token sacrificed for the drain", moves[i].Label, why)
	}
	if !strings.Contains(why, "drain kill") {
		t.Errorf("reason %q does not name the drain kill", why)
	}
	// At 30 life nobody dies: no sacrifice for the drain.
	v.Seats[1].Life = 30
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") {
		t.Errorf("at 30 life chose %q (%s)", moves[i].Label, why)
	}
}

// A drain trigger's target player is the opponent closest to dead, not
// the table's leader the plain pick goes after.
func TestDrainTriggerTargetsTheOpponentClosestToDead(t *testing.T) {
	artist := drainer(cardID(2), 0, "Blood Artist", 0, 1)
	ch := protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), PickTarget: &protocol.LegalTargetsView{}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(13)), newSeat(3, withLife(25))},
		withBattlefield(artist, creature(cardID(20), 1, "Craterhoof Behemoth", 5, 5), creature(cardID(21), 1, "Ghalta", 12, 12)),
		withTurn(9, 1, "postcombat_main"), withChoice(ch))
	pick := func(seat int) legal.Move {
		return choiceMove(t, 0, "c1", "target", map[string]any{"target": map[string]string{"kind": "player", "id": seatID(seat).String()}})
	}
	moves := []legal.Move{pick(0), pick(1), pick(2), pick(3)}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Fatalf("picked %d (%s), want the seat at 13", i, why)
	}
	if i, _ := decideOn(t, noDeathDrains(), v, moves...); i == 2 {
		t.Logf("the plain pick also takes the seat at 13")
	}
}

// #6595: Sanguine Bond's yield counts the life the bot's death drains
// gain, so with two drains on the battlefield it is worth more than
// with none.
func TestSanguineBondCountsTheDrainsLifeGain(t *testing.T) {
	bond := spell(cardID(9), 0, "Sanguine Bond", "{3}{B}{B}")
	bond.TypeLine = "Enchantment"
	bond.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "target opponent loses that much",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeThatMuch: true}}}
	filler := creature(cardID(8), 0, "Gray Ogre", 2, 2)
	filler.ManaCost = "{2}{B}{B}{B}"
	board := append(swamps(5, 40), drainer(cardID(1), 0, "Zulaport Cutthroat", 1, 0), drainer(cardID(2), 0, "Falkenrath Noble", 0, 1),
		creature(cardID(6), 0, "Bear", 2, 2))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bond, filler)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(8), "Cast Gray Ogre"), castMove(t, 0, cardID(9), "Cast Sanguine Bond")}
	with := valueOf(t, heuristic.New(), v, 2, moves...)
	without := valueOf(t, noDeathDrains(), v, 2, moves...)
	if with <= without {
		t.Errorf("Sanguine Bond scored %.2f with the drains counted, %.2f without: want more", with, without)
	}
}

// konradOthers is Syr Konrad, the Grim: 1 damage to each opponent whenever
// another creature dies, any player's (#6918).
func konradOthers(id string, opts ...cardOpt) protocol.CardView {
	c := creature(id, 0, "Syr Konrad, the Grim", 5, 4, opts...)
	c.ManaCost = "{3}{B}{B}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent", Purpose: &protocol.PurposeView{
		DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}}}
	return c
}

// #6918 (A-13016-sw R8): Syr Konrad is the only payoff, and he does not
// see his own death. Two Goats and Konrad die for 2, not 3: a seat at 3
// is out of reach, and Konrad is never fed to the outlet for a drain he
// no longer makes. A seat at 2 is a kill, and the Goats go first.
func TestAnotherCreaturePayoffDoesNotCountItsOwnDeath(t *testing.T) {
	goat := func(n int) protocol.CardView {
		c := creature(cardID(n), 0, "Goat", 0, 1)
		c.IsToken = true
		return c
	}
	board := append(swamps(2, 40), feeder(cardID(3), 0), konradOthers(cardID(1)), goat(5), goat(6))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(3)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Syr Konrad", cardID(1)),
		sacMove(t, 0, cardID(3), "Carrion Feeder: sacrifice Goat", cardID(5)),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "drain kill") || i == 1 {
		t.Fatalf("at 3 life chose %q (%s), want no drain kill", moves[i].Label, why)
	}
	v.Seats[1].Life = 2
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "drain kill") {
		t.Fatalf("at 2 life chose %q (%s), want a Goat sacrificed for the drain", moves[i].Label, why)
	}
	// With the Goats gone, Konrad is the last body: his death drains
	// nothing, so he is not sacrificed even with a seat at 1.
	board = append(swamps(2, 40), feeder(cardID(3), 0), konradOthers(cardID(1)))
	v = newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(1)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	if i, why := decideOn(t, heuristic.New(), v, moves[:2]...); i == 1 {
		t.Fatalf("sacrificed Konrad to himself (%s)", why)
	}
}
