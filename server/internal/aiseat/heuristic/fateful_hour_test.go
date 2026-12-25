package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fateful_hour_test.go — #8286: Courageous Resolve's fateful hour.

// courageousResolve is the card in hand, as the catalog declares it.
func courageousResolve(id string) protocol.CardView {
	c := spell(id, 0, "Courageous Resolve", "{2}{W}")
	c.TypeLine = "Instant"
	answers := []string{"protect"}
	c.Purpose = &protocol.PurposeView{Draws: 1, Answers: &answers, CantLoseAtLife: 5}
	return c
}

func noFatefulHour() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.FatefulHourSaves = false
	return heuristic.NewWithConfig(cfg)
}

// Seed 9595602, round 6 (data95): the bot is at 1 life after combat
// damage on an opponent's turn, and that opponent has a Walking Ballista
// with counters. Cast the fateful hour; without the switch it passed.
func TestFatefulHourCastAgainstAnOpponentsPings(t *testing.T) {
	cr := courageousResolve(cardID(5))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(1), withHand(cr)), newSeat(1, withLife(30)), newSeat(2, withLife(20))},
		withBattlefield(append(plainsBoard(3), ballista(cardID(20), 2, func(c *protocol.CardView) { c.Controller = seatID(1).String() }))...),
		withTurn(6, 1, "combat_damage"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Courageous Resolve")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || !strings.Contains(why, "fateful hour") {
		t.Fatalf("chose %q (%s), want the fateful hour", moves[i].Label, why)
	}
	if i, why := decideOn(t, noFatefulHour(), v, moves...); i == 1 {
		t.Logf("without FatefulHourSaves the bot also casts it (%s)", why)
	}
	// Above 5 life the clause does nothing: no fateful hour.
	v.Seats[0].Life = 6
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "fateful hour") {
		t.Errorf("at 6 life: %s", why)
	}
	// At 3 life the Ballista's two counters don't reach: not yet.
	v.Seats[0].Life = 3
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "fateful hour") {
		t.Errorf("at 3 life against 2 pings: %s", why)
	}
}

// No threat left this turn: an opponent's end step with nothing that
// pings. The spell keeps its ordinary price, and on the bot's own turn
// the clause is not read.
func TestFatefulHourHeldWithNothingToStop(t *testing.T) {
	cr := courageousResolve(cardID(5))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(1), withHand(cr)), newSeat(1, withLife(30)), newSeat(2, withLife(20))},
		withBattlefield(plainsBoard(3)...), withTurn(6, 1, "end"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Courageous Resolve")}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "fateful hour") {
		t.Errorf("with no threat: %s", why)
	}
	v = newView([]protocol.PlayerView{newSeat(0, withLife(1), withHand(cr)), newSeat(1, withLife(30)), newSeat(2, withLife(20))},
		withBattlefield(append(plainsBoard(3), ballista(cardID(20), 2, func(c *protocol.CardView) { c.Controller = seatID(1).String() }))...),
		withTurn(6, 0, "precombat_main"))
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "fateful hour") {
		t.Errorf("on its own turn: %s", why)
	}
}

// Lethal combat damage after blocks: two unblocked 3/3s at the bot on 4.
func TestFatefulHourCastAgainstLethalCombatDamage(t *testing.T) {
	cr := courageousResolve(cardID(5))
	a := creature(cardID(20), 1, "Bear", 3, 3)
	a.AttackingTarget, a.Tapped = seatID(0).String(), true
	b := creature(cardID(21), 1, "Bear", 3, 3)
	b.AttackingTarget, b.Tapped = seatID(0).String(), true
	v := newView([]protocol.PlayerView{newSeat(0, withLife(4), withHand(cr)), newSeat(1, withLife(30)), newSeat(2, withLife(20))},
		withBattlefield(append(plainsBoard(3), a, b)...), withTurn(6, 1, "declare_blockers"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Courageous Resolve")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || !strings.Contains(why, "lethal combat damage") {
		t.Fatalf("chose %q (%s), want the fateful hour", moves[i].Label, why)
	}
}

// The 9595602 window as it replays on develop: the Ballista's last ping
// is on the stack at the bot on 1, and the Ballista, out of counters, is
// in its owner's graveyard, where it carries ability_rows and no
// activated_abilities.
func TestFatefulHourCastAgainstAPingFromTheGraveyard(t *testing.T) {
	cr := courageousResolve(cardID(5))
	b := ballista(cardID(20), 0, func(c *protocol.CardView) { c.Controller = seatID(2).String(); c.Owner = seatID(2).String() })
	label := b.ActivatedAbilities[0].Label
	b.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: b.ActivatedAbilities[0].Purpose}}
	b.ActivatedAbilities = nil
	v := newView([]protocol.PlayerView{newSeat(0, withLife(1), withHand(cr)), newSeat(1, withLife(30)), newSeat(2, withLife(20), withGraveyardCards(b))},
		withBattlefield(plainsBoard(3)...), withTurn(6, 1, "combat_damage"))
	v.StackItems = []protocol.StackItemView{{
		ID: "ping", Kind: "activated", Controller: seatID(2).String(), SourceCardID: cardID(20), Label: label,
		Targets: []protocol.TargetRefView{{Kind: "player", ID: seatID(0).String()}},
	}}
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(5), "Cast Courageous Resolve")}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || !strings.Contains(why, "a loss on the stack") {
		t.Fatalf("chose %q (%s), want the fateful hour", moves[i].Label, why)
	}
	if i, why := decideOn(t, noFatefulHour(), v, moves...); i == 1 {
		t.Errorf("without FatefulHourSaves the bot cast it (%s)", why)
	}
}
