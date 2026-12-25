package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_removal_pick_test.go — #8302: Labyrinth of Skophos spent on an
// opponent's attacker aimed at another seat. data96, seed 9696600 round 8:
// heuristic2 on 14 removed Nighthawk Scavenger, which was attacking a seat
// on 4 (+12.69), and had nothing left for Selfless Squire.

// labyrinthLabel is Labyrinth of Skophos's catalog label
// (cards/kr/labyrinth_of_skophos.go).
const labyrinthLabel = "{4}, {T}: Remove target attacking or blocking creature from combat."

// labyrinthRank prices seat 0's Labyrinth of Skophos at a 6/3 of seat 1's
// in seat 1's declare-attackers step, attacking `at` (a seat id or a
// permanent id), with `board` beside it. A blocker's pick has at == "".
func labyrinthRank(t *testing.T, cfg heuristic.Config, at string, board ...protocol.CardView) float64 {
	t.Helper()
	lab := land(cardID(1), 0)
	lab.Name, lab.TypeLine = "Labyrinth of Skophos", "Land"
	lab.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: labyrinthLabel, TapCost: true, ManaCost: "{4}",
		Purpose: &protocol.PurposeView{RemovesAttacker: true}}}
	atk := creature(cardID(2), 1, "Nighthawk Scavenger", 6, 3)
	atk.Tapped, atk.AttackingTarget = true, at
	if at != "" {
		atk.AttackingTargetKind = "player"
		if at != seatID(0).String() && at != seatID(2).String() {
			atk.AttackingTargetKind = "planeswalker"
		}
	}
	bf := []protocol.CardView{lab, atk}
	for i := 0; i < 4; i++ {
		bf = append(bf, land(cardID(10+i), 0))
	}
	bf = append(bf, board...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1), newSeat(2, withLife(4)), newSeat(3)},
		withBattlefield(bf...), withTurn(8, 1, "declare_attackers"))
	v.Turn.PriorityHolder = 0
	m := activateMove(t, 0, lab.InstanceID, "Labyrinth of Skophos: "+labyrinthLabel, nil, map[string]string{"kind": "card", "id": atk.InstanceID})
	in := input(0, v, passMove(0), m)
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if c.Index == 1 {
			return c.Value
		}
	}
	t.Fatal("the Labyrinth was not ranked")
	return 0
}

func TestLabyrinthOnlyAtAnAttackerAimedAtMe(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.CombatRemovalAimsAtMe = false
	bar := on.PassThreshold
	elsewhere := seatID(2).String()
	if v := labyrinthRank(t, off, elsewhere); v <= bar {
		t.Fatalf("back-out: the Labyrinth at an attacker aimed at seat 2 is %.2f; want it to reproduce the pick above %.2f", v, bar)
	}
	if v := labyrinthRank(t, on, elsewhere); v > bar {
		t.Errorf("the Labyrinth at an attacker aimed at seat 2 is %.2f; want it under %.2f", v, bar)
	}
	// Aimed at the bot, or at its planeswalker, the pick keeps its price.
	if a, b := labyrinthRank(t, on, seatID(0).String()), labyrinthRank(t, off, seatID(0).String()); a != b || a <= bar {
		t.Errorf("the Labyrinth at an attacker aimed at me: %.2f on, %.2f off; want the same, above %.2f", a, b, bar)
	}
	walker := creature(cardID(3), 0, "My Walker", 0, 0)
	walker.TypeLine, walker.Counters = "Legendary Planeswalker — Someone", map[string]int{"loyalty": 5}
	if a, b := labyrinthRank(t, on, walker.InstanceID, walker), labyrinthRank(t, off, walker.InstanceID, walker); a != b {
		t.Errorf("the Labyrinth at an attacker aimed at my planeswalker: %.2f on, %.2f off; want the same", a, b)
	}
	// Aimed at another seat's planeswalker, it gives the bot nothing.
	theirs := creature(cardID(4), 2, "Their Walker", 0, 0)
	theirs.TypeLine, theirs.Counters = "Legendary Planeswalker — Someone", map[string]int{"loyalty": 5}
	if v := labyrinthRank(t, on, theirs.InstanceID, theirs); v > bar {
		t.Errorf("the Labyrinth at an attacker aimed at seat 2's planeswalker is %.2f; want it under %.2f", v, bar)
	}
	// A pick that isn't attacking (a blocker) keeps its price.
	if a, b := labyrinthRank(t, on, ""), labyrinthRank(t, off, ""); a != b {
		t.Errorf("the Labyrinth at a creature not attacking: %.2f on, %.2f off; want the same", a, b)
	}
}
