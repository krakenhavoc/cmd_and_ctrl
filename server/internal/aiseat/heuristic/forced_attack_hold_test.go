package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// forced_attack_hold_test.go pins #7164's Config.HoldForcedAttackMana
// (forced_attack_hold.go): the mana of Bident of Thassa's forced attack
// is kept through the bot's own turn when the attack is worth more than
// what the mana develops.

func noForcedHold() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.HoldForcedAttackMana = false
	return heuristic.NewWithConfig(cfg)
}

const (
	castCub  = "Cast Cub"
	castWurm = "Cast Wurm"
)

// forcedHoldInput is the bot's own main phase with Bident of Thassa, the
// given lands, and one creature card in hand on offer, opponents on seats 1
// and 2.
func forcedHoldInput(t *testing.T, lands, life int, label string, hand protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	board = append(append(manaLands(lands, 0, 90), forcer(cardID(1))), board...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand), withLife(life)), newSeat(1), newSeat(2)},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, hand.InstanceID, label),
		activateMove(t, 0, cardID(1), bidentLabel, &legal.MoveCost{Mana: "{1}{R}"}))
}

// forcer is bident with a red cost, which the test lands pay.
func forcer(id string) protocol.CardView {
	c := bident(id)
	c.ActivatedAbilities[0].ManaCost = "{1}{R}"
	return c
}

func cub() protocol.CardView { return creature(cardID(20), 0, "Cub", 2, 2) }

func stayHomes() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(5), 1, "Ogre", 4, 4), creature(cardID(6), 1, "Troll", 4, 4), creature(cardID(7), 1, "Giant", 5, 5),
	}
}

// TestBidentsManaIsHeldThroughTheBotsTurn: two lands, a 2/2 on offer,
// and an opponent with three big creatures that stayed home. Forcing
// them is worth more than the 2/2. Off, the 2/2 is cast and the row has
// no mana on that opponent's turn.
func TestBidentsManaIsHeldThroughTheBotsTurn(t *testing.T) {
	in := forcedHoldInput(t, 2, 40, castCub, cub(), stayHomes()...)
	if got := chose(t, in, decide(t, noForcedHold(), in)); got != castCub {
		t.Fatalf("without the hold the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Bident of Thassa") {
		t.Errorf("chose %q (%s), want a pass that holds Bident's mana", got, d.Reason)
	}
}

// TestBidentsHoldReadsThePurpose: the same row without its declared
// purpose holds nothing, whatever the card is called.
func TestBidentsHoldReadsThePurpose(t *testing.T) {
	in := forcedHoldInput(t, 2, 40, castCub, cub(), stayHomes()...)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; len(c.ActivatedAbilities) > 0 {
			c.ActivatedAbilities[0].Purpose.ForcesOpponentsAttack = false
		}
	}
	if d := decide(t, heuristic.New(), in); strings.Contains(d.Reason, "hold up") {
		t.Errorf("held %q for a row that declares no forced attack", d.Reason)
	}
}

// TestBidentsHoldGuards: what keeps the bot casting.
func TestBidentsHoldGuards(t *testing.T) {
	wurm := creature(cardID(20), 0, "Wurm", 7, 7)
	defender := func(c protocol.CardView) protocol.CardView {
		c.Abilities = append(c.Abilities, "defender")
		return c
	}
	tapped := func(c protocol.CardView) protocol.CardView {
		c.Tapped = true
		return c
	}
	each := func(f func(protocol.CardView) protocol.CardView) []protocol.CardView {
		out := stayHomes()
		for i := range out {
			out[i] = f(out[i])
		}
		return out
	}
	tests := []struct {
		name  string
		lands int
		life  int
		label string
		hand  protocol.CardView
		board []protocol.CardView
	}{
		{"a better use of the mana wins", 2, 40, castWurm, wurm, stayHomes()},
		{"the mana pays for both", 4, 40, castCub, cub(), stayHomes()},
		{"no opposing creature", 2, 40, castCub, cub(), nil},
		{"only defenders", 2, 40, castCub, cub(), each(defender)},
		{"they attacked on their own", 2, 40, castCub, cub(), each(tapped)},
		{"the attackers could kill the bot", 2, 13, castCub, cub(), stayHomes()},
		{"the bot is the one hurt", 2, 14, castCub, cub(), append(stayHomes(),
			// The other opponent has blockers, the bot has none.
			defender(creature(cardID(8), 2, "Wall", 0, 6)), defender(creature(cardID(9), 2, "Wall", 0, 6)))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := forcedHoldInput(t, tc.lands, tc.life, tc.label, tc.hand, tc.board...)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != tc.label {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, tc.label)
			}
		})
	}
}

// TestATappedBidentHoldsNothing: the row cannot be used before the bot
// untaps.
func TestATappedBidentHoldsNothing(t *testing.T) {
	in := forcedHoldInput(t, 2, 40, castCub, cub(), stayHomes()...)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Bident of Thassa" {
			c.Tapped = true
		}
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != castCub {
		t.Errorf("chose %q (%s), want the cast", chose(t, in, d), d.Reason)
	}
}

// TestBidentForcesAttackersIntoTheBotsBlockers: at the opponent's
// beginning of combat, a 4/4 alone does not clear the instant bar. With
// the bot's 6/6 at home and nobody else to attack, it is forced into the
// block that kills it.
func TestBidentForcesAttackersIntoTheBotsBlockers(t *testing.T) {
	board := append(manaLands(2, 0, 90), forcer(cardID(1)),
		creature(cardID(2), 0, "Colossus", 6, 6), creature(cardID(5), 1, "Ogre", 4, 4))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(9, 1, "begin_combat"))
	in := input(0, v, passMove(0), activateMove(t, 0, cardID(1), bidentLabel, &legal.MoveCost{Mana: "{1}{R}"}))
	if got := chose(t, in, decide(t, noForcedHold(), in)); got != "Pass priority" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != bidentLabel {
		t.Errorf("chose %q (%s), want the forced attack into the 6/6", got, d.Reason)
	}

	// With a third player the Ogre attacks there instead.
	v = newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}, withBattlefield(board...), withTurn(9, 1, "begin_combat"))
	in = input(0, v, passMove(0), activateMove(t, 0, cardID(1), bidentLabel, &legal.MoveCost{Mana: "{1}{R}"}))
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%s) with another player to attack, want a pass", got, d.Reason)
	}
}

// TestBidentsColourIsKeptWhenACastIsPaid: with an Island among the
// sources, paying for another cast prices the Island as a held card's.
func TestBidentsColourIsKeptWhenACastIsPaid(t *testing.T) {
	island := manaLand(cardID(30), 0, "Island", "Basic Land — Island", "{U}")
	board := append(manaLands(3, 0, 90), island, bident(cardID(1)))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cub())), newSeat(1), newSeat(2)},
		withBattlefield(append(board, stayHomes()...)...), withTurn(9, 0, "precombat_main"))
	on := keepPrice(t, heuristic.New(), v, cub())(island.InstanceID)
	off := keepPrice(t, noForcedHold(), v, cub())(island.InstanceID)
	if on <= off || on < 3 {
		t.Errorf("the Island is worth %.2f kept, %.2f with the switch off; want it reserved for Bident", on, off)
	}
}

// TestNoActivationWaitsForBidentsMana: ActivationsKeepAnswer (#6770)
// keeps a counterspell's or a shield's mana from an activation, not the
// forced attack's.
func TestNoActivationWaitsForBidentsMana(t *testing.T) {
	in := reclamationTable(t, 3, 1, "precombat_main")
	in.View.Seats[0].Hand = protocol.ZoneView{Kind: "hand", Owner: in.View.Seats[0].ID}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, forcer(cardID(1)),
		creature(cardID(7), 2, "Troll", 4, 4), creature(cardID(8), 2, "Ogre", 4, 4))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != reclaim {
		t.Errorf("chose %q (%q), want the activation: Bident's mana is no answer", got, d.Reason)
	}
}
