package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pinger_test.go — #6610: a pinger's damage is a piece of the kill.

func noPings() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PingKills = false
	return heuristic.NewWithConfig(cfg)
}

// ballista is Walking Ballista with n +1/+1 counters and its ping row.
func ballista(id string, n int, opts ...cardOpt) protocol.CardView {
	c := creature(id, 0, "Walking Ballista", n, n, opts...)
	c.ManaCost = "{X}{X}"
	c.Counters = map[string]int{"+1/+1": n}
	row := protocol.ActivatedAbilityView{Index: 1,
		Label:      "Remove a +1/+1 counter from this creature: It deals 1 damage to any target.",
		TargetMode: "any",
		Purpose:    &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}},
	}
	row.CounterCostN, row.CounterCostKind, row.CounterCostSelf = 1, "+1/+1", true
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{row}
	return c
}

// pingMove is an activation of src's row index aimed at a seat.
func pingMove(t *testing.T, src string, index, seat int, label string) legal.Move {
	m := activateMove(t, 0, src, label, nil, map[string]string{"kind": "player", "id": seatID(seat).String()})
	m.Params = mustJSON(t, map[string]any{"source_card_id": src, "ability_index": index,
		"targets": []map[string]string{{"kind": "player", "id": seatID(seat).String()}}})
	return m
}

// A Ballista with four counters and an opponent at 3: ping it out. The
// ping is priced at the counter it spends, so without the finish the
// bot passes.
func TestBallistaPingsOutAnOpponentWithinReach(t *testing.T) {
	b := ballista(cardID(1), 4)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(30)), newSeat(2, withLife(3))},
		withBattlefield(append(swamps(3, 40), b)...), withTurn(9, 1, "end"))
	moves := []legal.Move{passMove(0),
		pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping heuristic1"),
		pingMove(t, cardID(1), 1, 2, "Walking Ballista: ping heuristic2"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "ping kill") {
		t.Fatalf("chose %q (%s), want the ping at the seat at 3", moves[i].Label, why)
	}
	if i, why := decideOn(t, noPings(), v, moves...); i == 2 {
		t.Logf("without PingKills the bot also pings (%s)", why)
	}
	// At 5 the pings do not reach: no finish.
	v.Seats[2].Life = 5
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "ping kill") {
		t.Errorf("at 5 life: %s", why)
	}
}

// In its own combat, after blocks, the pings and the unblocked attack
// together: a 5/5 unblocked at a seat at 7 and a blocked Ballista with
// two counters. The Ballista pings before it dies in the block.
func TestBlockedBallistaPingsForTheKill(t *testing.T) {
	b := ballista(cardID(1), 2)
	b.AttackingTarget = seatID(1).String()
	b.Tapped = true
	big := creature(cardID(2), 0, "Troll", 5, 5)
	big.AttackingTarget = seatID(1).String()
	big.Tapped = true
	wall := creature(cardID(20), 1, "Wall", 0, 6)
	wall.BlockingTarget = cardID(1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(7)), newSeat(2, withLife(30))},
		withBattlefield(b, big, wall), withTurn(9, 0, "declare_blockers"))
	moves := []legal.Move{passMove(0),
		pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping heuristic1"),
		pingMove(t, cardID(1), 1, 2, "Walking Ballista: ping heuristic2"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 1 || !strings.Contains(why, "ping kill") {
		t.Fatalf("chose %q (%s), want the ping at the seat at 7", moves[i].Label, why)
	}
}

// The kill search counts the pings: a Lightning Bolt and a Ballista's
// three counters kill a seat at 6 that neither does alone, and the
// Ballista does not swing.
func TestKillSearchCountsThePings(t *testing.T) {
	b := ballista(cardID(1), 3)
	bolt := spell(cardID(5), 0, "Lightning Bolt", "{R}")
	bolt.TypeLine = "Instant"
	bolt.TargetMode = "any"
	bolt.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 3}}}
	value := creature(cardID(6), 0, "Big Ogre", 4, 4)
	value.ManaCost = "{R}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bolt, value)), newSeat(1, withLife(30)), newSeat(2, withLife(6))},
		withBattlefield(append(fiveMountains(), b, creature(cardID(21), 2, "Wall", 0, 8))...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(6), "Cast Big Ogre"),
		castMove(t, 0, cardID(5), "Cast Lightning Bolt targeting heuristic2", map[string]string{"kind": "player", "id": seatID(2).String()}),
		castMove(t, 0, cardID(5), "Cast Lightning Bolt targeting heuristic1", map[string]string{"kind": "player", "id": seatID(1).String()}),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "lethal line") {
		t.Fatalf("chose %q (%s), want the Bolt at the seat at 6", moves[i].Label, why)
	}
	if _, why := decideOn(t, noPings(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("without PingKills the search found %s", why)
	}
}

// A Goblin Bombardment and three tokens against a seat at 3, with no
// drain on the battlefield: each sacrifice pings the seat, so the bot
// sacrifices a token at it.
func TestPingingOutletSacrificesForTheKill(t *testing.T) {
	bomb := spell(cardID(1), 0, "Goblin Bombardment", "{1}{R}")
	bomb.TypeLine = "Enchantment"
	bomb.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: 1 damage to any target", SacrificeOutlet: true}}
	bomb.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, SacrificeLabel: "a creature", TargetMode: "any",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 1}}}}}
	var board []protocol.CardView
	for i := 0; i < 3; i++ {
		tok := creature(cardID(10+i), 0, "Goblin", 1, 1, sick())
		tok.IsToken = true
		board = append(board, tok)
	}
	board = append(board, bomb)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(30)), newSeat(2, withLife(3))},
		withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	sac := func(victim string, seat int) legal.Move {
		m := sacMove(t, 0, cardID(1), "Goblin Bombardment: sacrifice "+victim, victim)
		m.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0, "sacrifice_ids": []string{victim},
			"targets": []map[string]string{{"kind": "player", "id": seatID(seat).String()}}})
		return m
	}
	moves := []legal.Move{passMove(0), sac(cardID(10), 1), sac(cardID(10), 2)}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 {
		t.Fatalf("chose %q (%s), want a sacrifice aimed at the seat at 3", moves[i].Label, why)
	}
	if i, why := decideOn(t, noPings(), v, moves...); i == 2 && strings.Contains(why, "drain kill") {
		t.Errorf("without PingKills the drain kill saw the outlet's pings: %s", why)
	}
}
