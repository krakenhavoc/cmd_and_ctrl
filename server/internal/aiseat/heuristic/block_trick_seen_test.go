package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_trick_seen_test.go — Config.BlockTrickSeen (#9626): trickRisk's
// chance of a pump on the attacker read from the tricks its controller
// has shown, gated on an open pump colour.

// A lone blocker that loses nothing is a free block (BlockFreeSurvivors,
// block_free.go) and skips trickRisk unless the attacker has prowess; the
// charge bites in gang blocks. These tests turn that exemption off to
// read trickRisk on one blocker.
func flatTrick(c *heuristic.Config) { c.BlockFreeSurvivors = false }

func blockTrickSeen(c *heuristic.Config) { flatTrick(c); c.BlockTrickSeen = true }

// pumpCard is an instant Giant Growth in seat 1's graveyard.
func pumpCard(id string) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: "Giant Growth", Owner: seatID(1).String(), TypeLine: "Instant", ManaCost: "{G}",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{
			UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Power: 3, Toughness: 3}}}}}
}

// trickIsland is an untapped Island of seat 1.
func trickIsland(id string) protocol.CardView {
	l := land(id, 1)
	l.Name, l.TypeLine = "Island", "Basic Land — Island"
	l.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{U}"}}
	return l
}

func trickBlockTable(lands []protocol.CardView, grave ...protocol.CardView) blockTable {
	return blockTable{
		life:      28,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Hill Giant", 3, 3)},
		blockers:  []protocol.CardView{withRow(creature(cardID(1), 0, "Yawgmoth, Thran Physician", 2, 4), "Proliferate", false)},
		others:    lands,
		opp:       []seatOpt{withHandCount(3), withGraveyardCards(grave...)},
	}
}

// The flat share turns down a block that lives by one point against any
// open mana; read from the tricks shown, a seat that has shown none is
// barely charged, one that has shown two pumps is charged more than the
// flat guess, and an Island alone charges nothing.
func TestBlockTrickSeenReadsShownTricks(t *testing.T) {
	mountains := []protocol.CardView{land(cardID(800), 1), land(cardID(801), 1)}
	if got := trickBlockTable(mountains).decide(t, flatTrick); got != "No blocks" {
		t.Fatalf("flat share: chose %q; want No blocks against open mana", got)
	}
	if got := trickBlockTable(mountains).decide(t, blockTrickSeen); got == "No blocks" {
		t.Fatal("no trick shown: the block should be taken")
	}
	shown := trickBlockTable(mountains, pumpCard(cardID(700)), pumpCard(cardID(701)))
	if got := shown.decide(t, blockTrickSeen); got != "No blocks" {
		t.Fatalf("two pumps shown: chose %q; want No blocks", got)
	}
	islands := trickBlockTable([]protocol.CardView{trickIsland(cardID(800)), trickIsland(cardID(801))}, pumpCard(cardID(700)), pumpCard(cardID(701)))
	if got := islands.decide(t, flatTrick); got != "No blocks" {
		t.Fatalf("flat share, Islands open: chose %q; want No blocks (no colour gate)", got)
	}
	if got := islands.decide(t, blockTrickSeen); got == "No blocks" {
		t.Fatal("only Islands open: no pump colour, the block should be taken")
	}
}

// A prowess attacker keeps the flat share: any spell grows it.
func TestBlockTrickSeenKeepsProwessFlat(t *testing.T) {
	b := blockTable{
		life:      28,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Stormcatch Mentor", 3, 3, keywords("prowess"))},
		blockers:  []protocol.CardView{withRow(creature(cardID(1), 0, "Yawgmoth, Thran Physician", 2, 4), "Proliferate", false)},
		others:    []protocol.CardView{trickIsland(cardID(800)), trickIsland(cardID(801))},
		opp:       []seatOpt{withHandCount(3)},
	}
	if got := b.decide(t, blockTrickSeen); got != "No blocks" {
		t.Fatalf("prowess attacker: chose %q; want No blocks", got)
	}
}
