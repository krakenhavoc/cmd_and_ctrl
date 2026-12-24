package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_spare_token_test.go pins Config.BlockSpareToken (#6791) on the
// shape of judged-591102c2-1494-s0: seven 1/2 Plants untapped at 21 life,
// and Purphoros, a 7/5 commander, attacking alone.

func plants(n int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, asToken(creature(cardID(1+i), 0, "Plant", 1, 2)))
	}
	return out
}

func plantsPurphoros() protocol.CardView {
	return creature(cardID(900), 1, "Purphoros", 7, 5, commander(), keywords("indestructible"))
}

func TestASparePlantChumpsPurphoros(t *testing.T) {
	b := blockTable{life: 21, attackers: []protocol.CardView{plantsPurphoros()}, blockers: plants(7)}
	if got := b.decide(t, nil); got != "Block Purphoros with Plant" {
		t.Fatalf("chose %q; want a Plant chump", got)
	}
	if got := b.decide(t, func(c *heuristic.Config) { c.BlockSpareToken = false }); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
	// At 40 life the commander-damage track is the short one: 7, 14, 21.
	b.life = 40
	if got := b.decide(t, nil); got != "Block Purphoros with Plant" {
		t.Fatalf("at 40: chose %q; want a Plant chump for commander damage", got)
	}
}

func TestATokenIsNotSparedForAChumpWhen(t *testing.T) {
	bear := creature(cardID(901), 1, "Grizzly Bears", 7, 5, keywords("indestructible"))
	flier := creature(cardID(902), 1, "Dragon", 7, 5, keywords("flying", "indestructible"))
	oneSpare := append(plants(1), creature(cardID(20), 0, "Grizzly Bears", 2, 2))
	reach := asToken(creature(cardID(1), 0, "Spider", 1, 2, keywords("reach")))
	for name, b := range map[string]blockTable{
		"the hit is a small share of life":     {life: 40, attackers: []protocol.CardView{bear}, blockers: plants(7)},
		"it is the only token":                 {life: 21, attackers: []protocol.CardView{plantsPurphoros()}, blockers: oneSpare},
		"no other token can block that flier":  {life: 21, attackers: []protocol.CardView{flier}, blockers: []protocol.CardView{reach}, others: plants(8)[1:]},
		"the bot's next attack needs them all": {life: 21, attackers: []protocol.CardView{plantsPurphoros()}, blockers: plants(7), opp: []seatOpt{withLife(7)}},
	} {
		if got := b.decide(t, nil); got != "No blocks" {
			t.Errorf("%s: chose %q; want No blocks", name, got)
		}
	}
	// A creature card is never the spare body.
	b := blockTable{life: 21, attackers: []protocol.CardView{plantsPurphoros()}, blockers: []protocol.CardView{creature(cardID(30), 0, "Llanowar Elves", 1, 1)}, others: plants(7)}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Errorf("a card: chose %q; want No blocks", got)
	}
}

// A chump pays for the damage it stops and not again for the hit's trigger:
// #7235's BlockStopsHits leaves a block that only loses its blocker alone.
func TestASpareChumpCountsTheHitOnce(t *testing.T) {
	ninja := creature(cardID(900), 1, "Ninja", 7, 5, keywords("indestructible"))
	ninja.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw two cards",
		Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player", Draws: 2}}}
	plant := plants(7)
	cards := append([]protocol.CardView{}, plant...)
	ninja.Tapped = true
	ninja.AttackingTarget = seatID(0).String()
	cards = append(cards, ninja)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(21)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, plant[0].InstanceID, ninja.InstanceID), finishBlocksMove(0))
	on := decideWith(t, in, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockStopsHits = false })
	if on.Index != 0 || on.Reason != off.Reason {
		t.Errorf("chose %d %q, and %q without BlockStopsHits; want the same chump at the same price", on.Index, on.Reason, off.Reason)
	}
}
