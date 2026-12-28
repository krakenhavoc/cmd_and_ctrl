package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// restack_copies_test.go covers #8376's Config.RestacksAcrossCopies
// (own_stack.go). `heuristic-without:RestacksAcrossCopies` seats today's
// heuristic without it.

const endbringerRow = "{C}, {T}: Target creature can't attack or block this turn."

// endbringerCopy is one of seat 0's Endbringers, with its "can't attack or
// block" row declared as Endbringer's catalog row declares it, or with a
// -1/-1 shrink in place of the restriction when shrink is set.
func endbringerCopy(id string, shrink bool) protocol.CardView {
	c := creature(id, 0, "Endbringer", 5, 5)
	e := protocol.TargetPurposeView{Slot: 0, UntilEndOfTurn: "harm"}
	if shrink {
		e.Pump = &protocol.PumpView{Power: -1, Toughness: -1}
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: endbringerRow, ManaCost: "{C}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"restrict"}, Targets: &[]protocol.TargetPurposeView{e}}}}
	return c
}

// endbringerBoard is data101's seed 10110500, round 10, made small: seat 0
// at 15 life in its own precombat main, with three Endbringers. The first
// one's activation at Ancient Stone Idol is still on the stack, and
// Clavileño is another blocker.
func endbringerBoard(t *testing.T, shrink bool) aiseat.Input {
	t.Helper()
	idol := creature(cardID(40), 1, "Ancient Stone Idol", 12, 12)
	clav := creature(cardID(41), 1, "Clavileño, First of the Blessed", 4, 4)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(15)), newSeat(1, withLife(20)), newSeat(2), newSeat(3)},
		withBattlefield(append(manaLands(6, 0, 100), endbringerCopy(cardID(1), shrink), endbringerCopy(cardID(2), shrink),
			endbringerCopy(cardID(3), shrink), idol, clav)...),
		withTurn(37, 0, "precombat_main"),
		withStackItems(protocol.StackItemView{
			ID: "item-e1", Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(1), Label: endbringerRow,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(40)}},
		}))
	cost := &legal.MoveCost{Mana: "{C}"}
	return input(0, v, passMove(0),
		activateMove(t, 0, cardID(2), "Endbringer: "+endbringerRow+" targeting Ancient Stone Idol", cost, cardTarget(cardID(40))),
		activateMove(t, 0, cardID(2), "Endbringer: "+endbringerRow+" targeting Clavileño", cost, cardTarget(cardID(41))))
}

// The second Endbringer's lock at the Idol the first already locks is
// priced below a pass; the lock at the other blocker is not. #9466's
// RestrictRowStopsCombat is off on both sides: with it a lock is worth the
// attack it opens, and this one opens none, seats 2 and 3 having no blocker.
func TestASecondCopysRestrictionIsNotRestacked(t *testing.T) {
	in := endbringerBoard(t, false)
	idol, clav := in.Moves[1].Label, in.Moves[2].Label
	now := withConfig(func(c *heuristic.Config) { c.RestrictRowStopsCombat = false })
	if v := rankValue(t, now, in, idol); v >= 0 {
		t.Errorf("the Idol again: priced %+.2f, want below a pass", v)
	}
	if v := rankValue(t, now, in, clav); v < 0 {
		t.Errorf("Clavileño: priced %+.2f, want it left alone", v)
	}
	old := withConfig(func(c *heuristic.Config) { c.RestacksAcrossCopies, c.RestrictRowStopsCombat = false, false })
	if v := rankValue(t, old, in, idol); v < 0 {
		t.Errorf("switch off: the Idol again priced %+.2f; the test no longer shows the difference", v)
	}
}

// A shrink adds up, so a second copy's -1/-1 is still priced.
func TestASecondCopysShrinkStillStacks(t *testing.T) {
	in := endbringerBoard(t, true)
	if v := rankValue(t, heuristic.New(), in, in.Moves[1].Label); v == -1 {
		t.Errorf("a stacking shrink was priced as a restack")
	}
}
