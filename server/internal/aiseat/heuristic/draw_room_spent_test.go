package heuristic_test

import (
	"context"
	"fmt"
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_room_spent_test.go is Config.DrawRoomReadsSpentTurn (#9593): on the
// bot's own turn, drawRoom's play before the cleanup is counted only when the
// bot can still make one after paying for the draw.

func noSpentTurnRoom() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.DrawRoomReadsSpentTurn = false
	return c
}

// readTheBones is Read the Bones as the wire showed it on seed 27010022:
// draw two and scry two for {2}{B}.
func readTheBones(id string) protocol.CardView {
	return sorcery(id, 0, "Read the Bones", "{2}{B}", &protocol.PurposeView{Draws: 2, Scry: 2, Answers: &[]string{"value"}})
}

// spentTable is the bot's own main phase in round 3: Read the Bones and
// `held` other cards in hand (extraHand, then fillers costing fillerCost),
// `sources` untapped Swamps and extraBF on the battlefield, and the land drop
// made unless dropLeft. extraMoves are casts offered beside the draw.
type spentTable struct {
	held       int
	fillerCost string
	sources    int
	dropLeft   bool
	extraHand  []protocol.CardView
	extraBF    []protocol.CardView
	extraMoves func(t *testing.T) []moveSpec
}

type moveSpec struct {
	id, label string
	targets   []map[string]string
}

func (tb spentTable) input(t *testing.T) aiseat.Input {
	t.Helper()
	bones := readTheBones(cardID(20))
	hand := []protocol.CardView{bones}
	hand = append(hand, tb.extraHand...)
	for i := len(hand); i < tb.held+1; i++ {
		hand = append(hand, spell(cardID(70+i), 0, fmt.Sprintf("Filler %d", i), tb.fillerCost))
	}
	bf := append([]protocol.CardView(nil), tb.extraBF...)
	for i := 0; i < tb.sources; i++ {
		bf = append(bf, manaLand(cardID(100+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	me := newSeat(0, withHand(hand...))
	me.LandDropsPerTurn, me.LandsPlayedThisTurn = 1, 1
	if tb.dropLeft {
		me.LandsPlayedThisTurn = 0
	}
	v := newView([]protocol.PlayerView{me, newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5)), newSeat(3, withHandCount(5))},
		withBattlefield(bf...), withTurn(3, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, bones.InstanceID, "Cast Read the Bones"))
	if tb.extraMoves != nil {
		for _, m := range tb.extraMoves(t) {
			in.Moves = append(in.Moves, castMove(t, 0, m.id, m.label, m.targets...))
		}
	}
	return in
}

// bonesPrice is Read the Bones's rank value at the table.
func (tb spentTable) bonesPrice(t *testing.T, cfg heuristic.Config) float64 {
	t.Helper()
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), tb.input(t)) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("Read the Bones not ranked")
	return 0
}

// A hand of seven, the land drop made and the last three mana spent on the
// draw: one of its two cards is discarded in this turn's cleanup, so it is
// worth a quarter of a card, not a whole one.
func TestADrawOnASpentTurnLosesTheCardPastTheRoom(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	tb := spentTable{held: 6, fillerCost: "{9}", sources: 3}
	on, off := tb.bonesPrice(t, cfg), tb.bonesPrice(t, noSpentTurnRoom())
	if d, want := off-on, (1-0.25)*cfg.Weights.Hand; math.Abs(d-want) > 1e-9 {
		t.Errorf("Read the Bones on a spent turn: %.2f with the switch, %.2f without; want %.2f less", on, off, want)
	}
}

// The play is still counted when the bot can make it: a land drop left, a
// card in hand the mana left pays for, a hand with room for both cards, or
// no maximum hand size.
func TestADrawKeepsThePlayItCanStillMake(t *testing.T) {
	for _, tc := range []struct {
		name string
		tb   spentTable
	}{
		{"the land drop left", spentTable{held: 6, fillerCost: "{9}", sources: 3, dropLeft: true}},
		{"a two-drop the mana left pays for", spentTable{held: 6, fillerCost: "{1}{B}", sources: 5}},
		{"a hand of four", spentTable{held: 3, fillerCost: "{9}", sources: 3}},
	} {
		on, off := tc.tb.bonesPrice(t, heuristic.DefaultConfig()), tc.tb.bonesPrice(t, noSpentTurnRoom())
		if on != off {
			t.Errorf("%s: Read the Bones %.2f with the switch, %.2f without; want the same", tc.name, on, off)
		}
	}
	// Mana left that pays for nothing in hand is no play.
	tb := spentTable{held: 6, fillerCost: "{9}", sources: 5}
	if on, off := tb.bonesPrice(t, heuristic.DefaultConfig()), tb.bonesPrice(t, noSpentTurnRoom()); on >= off {
		t.Errorf("two mana left and nothing to cast with it: Read the Bones %.2f with the switch, %.2f without; want less", on, off)
	}
}

// Seed 27010022, round 3 (#9593), cut down: three Swamps, the land drop
// made, Murder held for an opposing creature and Read the Bones in a hand
// of seven. The bot cast Read the Bones, could no longer cast Murder before
// its next turn and discarded Exsanguinate in the cleanup. Now Murder's mana
// stays open.
func TestASpentTurnDrawYieldsToHeldRemoval(t *testing.T) {
	liberator := creature(cardID(1), 1, "Fearless Liberator", 2, 1)
	liberator.AbilityRows = []protocol.AbilityRowView{{Kind: "activated",
		Label:   "Boast — {2}{R}: Create a 2/1 red Dwarf Berserker creature token.",
		Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}}}}
	murder := spell(cardID(30), 0, "Murder", "{1}{B}{B}")
	murder.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	tb := spentTable{held: 6, fillerCost: "{9}", sources: 3,
		extraHand: []protocol.CardView{murder}, extraBF: []protocol.CardView{liberator},
		extraMoves: func(t *testing.T) []moveSpec {
			return []moveSpec{{murder.InstanceID, "Murder the Liberator", []map[string]string{cardTarget(liberator.InstanceID)}}}
		}}
	in := tb.input(t)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Cast Read the Bones" {
		t.Errorf("chose %q, want Murder's mana kept open", got)
	}
	if d := decide(t, heuristic.NewWithConfig(noSpentTurnRoom()), in); chose(t, in, d) != "Cast Read the Bones" {
		got := chose(t, in, d) + " / " + d.Reason
		t.Errorf("with DrawRoomReadsSpentTurn off chose %q; the test no longer shows the difference", got)
	}
}

func TestDrawRoomReadsSpentTurnIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().DrawRoomReadsSpentTurn {
		t.Error("DefaultConfig does not read the spent turn's room; want it on")
	}
	if heuristic.BaselineConfig().DrawRoomReadsSpentTurn {
		t.Error("BaselineConfig reads the spent turn's room; want it off")
	}
}
