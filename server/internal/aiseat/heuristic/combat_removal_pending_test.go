package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_removal_pending_test.go — #8380: data101, seed 10110601 round 13.
// heuristic3 on 22 life faced a 16/16 trampling Kalonian Hydra, Evercoat
// Ursine and Tekuthal. It activated Labyrinth of Skophos at the Hydra,
// then, with that on the stack, cast Fateful Absence at the same Hydra at
// the price it had on an empty stack: the Hydra's 16 combat damage, and
// the lethal attack it was part of, were still counted at the bot.

// labyrinthAbsenceTable is that window cut down: seat 1's declare blockers step,
// no blocks, the bot's own Labyrinth activation at the Hydra on the stack,
// and Fateful Absence with two lands.
func labyrinthAbsenceTable(t *testing.T, pending bool) aiseat.Input {
	t.Helper()
	me := seatID(0).String()
	hydra := creature(cardID(1), 1, "Kalonian Hydra", 16, 16, keywords("trample"))
	hydra.Counters = map[string]int{"+1/+1": 16}
	ursine := creature(cardID(2), 1, "Evercoat Ursine", 6, 6, keywords("trample"))
	tek := creature(cardID(3), 1, "Tekuthal, Inquiry Dominus", 1, 5, keywords("flying"))
	for _, a := range []*protocol.CardView{&hydra, &ursine, &tek} {
		a.Tapped, a.AttackingTarget, a.AttackingTargetKind = true, me, "player"
	}
	lab := land(cardID(4), 0)
	lab.Name, lab.TypeLine, lab.Tapped = "Labyrinth of Skophos", "Land", true
	lab.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: labyrinthLabel, TapCost: true, ManaCost: "{4}",
		Purpose: &protocol.PurposeView{RemovesAttacker: true}}}
	absence := spell(cardID(20), 0, "Fateful Absence", "{W}")
	absence.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	bf := append([]protocol.CardView{hydra, ursine, tek, lab}, manaLands(2, 0, 100)...)
	opts := []viewOpt{withBattlefield(bf...), withTurn(13, 1, "declare_blockers")}
	if pending {
		opts = append(opts, withStackItems(protocol.StackItemView{ID: "item-lab", Kind: "activated", Controller: me,
			SourceCardID: lab.InstanceID, Label: labyrinthLabel, Targets: []protocol.TargetRefView{{Kind: "card", ID: hydra.InstanceID}}}))
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(absence), withLife(22)),
		newSeat(1, withHandCount(3)),
		newSeat(2, withHandCount(3)),
		newSeat(3, withHandCount(3)),
	}, opts...)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, absence.InstanceID, "Absence at the Hydra", cardTarget(hydra.InstanceID)),
		castMove(t, 0, absence.InstanceID, "Absence at the Ursine", cardTarget(ursine.InstanceID)),
		castMove(t, 0, absence.InstanceID, "Absence at Tekuthal", cardTarget(tek.InstanceID)))
}

func TestPendingCombatRemovalTakesTheAttackersDamage(t *testing.T) {
	on := heuristic.New()
	off := withConfig(func(c *heuristic.Config) { c.PendingCombatRemoval = false })
	empty, pending := labyrinthAbsenceTable(t, false), labyrinthAbsenceTable(t, true)
	for _, l := range []string{"Absence at the Hydra", "Absence at the Ursine", "Absence at Tekuthal"} {
		t.Logf("%s: empty %.2f, pending off %.2f, pending on %.2f", l,
			rankValue(t, on, empty, l), rankValue(t, off, pending, l), rankValue(t, on, pending, l))
	}
	// Back-out: with the switch off the Hydra pick keeps its empty-stack price.
	h0, hOff, hOn := rankValue(t, on, empty, "Absence at the Hydra"), rankValue(t, off, pending, "Absence at the Hydra"), rankValue(t, on, pending, "Absence at the Hydra")
	if hOff != h0 {
		t.Fatalf("back-out: with the switch off the Hydra pick is %.2f over the Labyrinth, %.2f on an empty stack; want the same", hOff, h0)
	}
	// On: the Hydra's damage leaves with it, so the pick loses its
	// lethal-attack credit.
	if hOn >= h0 {
		t.Errorf("the Hydra pick over the Labyrinth is %.2f, on an empty stack %.2f; want it lower", hOn, h0)
	}
	// A fog: Riot Control is cast to stop the lethal attack, but not once
	// the bot's own Labyrinth has taken the Hydra out of it, leaving 7.
	fog := labyrinthAbsenceTable(t, true)
	fog.View.Seats[0].Hand.Cards = []protocol.CardView{riotControl(cardID(21))}
	fog.View.Seats[0].Hand.Count = 1
	fog.View.Battlefield.Cards = append(fog.View.Battlefield.Cards, plains(cardID(200)))
	fog.Moves = []legal.Move{passMove(0), castMove(t, 0, cardID(21), "Riot Control")}
	t.Logf("Riot Control: off %.2f (%s), on %.2f (%s)", rankValue(t, off, fog, "Riot Control"), decide(t, off, fog).Reason, rankValue(t, on, fog, "Riot Control"), decide(t, on, fog).Reason)
	if got := chose(t, fog, decide(t, off, fog)); got != "Riot Control" {
		t.Errorf("back-out: with the switch off chose %q; want Riot Control against the lethal attack", got)
	}
	if got := chose(t, fog, decide(t, on, fog)); got == "Riot Control" {
		t.Errorf("cast Riot Control with the Labyrinth already taking the Hydra: 7 of 22 is no lethal attack")
	}
	// Its body still outranks the Ursine's: a 16/16 Hydra that doubles its
	// counters each attack is the kill, the Labyrinth's mana already spent.
	if uOn := rankValue(t, on, pending, "Absence at the Ursine"); hOn <= uOn {
		t.Errorf("over the Labyrinth the Hydra pick is %.2f, the Ursine %.2f; want the Hydra still first", hOn, uOn)
	}
	// An empty stack is unchanged.
	if v := rankValue(t, off, empty, "Absence at the Hydra"); v != h0 {
		t.Errorf("on an empty stack the Hydra pick is %.2f off, %.2f on; want the same", v, h0)
	}
}
