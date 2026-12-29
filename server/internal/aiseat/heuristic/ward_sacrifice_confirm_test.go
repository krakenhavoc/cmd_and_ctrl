package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_sacrifice_confirm_test.go is Config.WardSacrificeWeighed (#9827).
//
// Seed 12110300, round 8 (judged121): copies of Eldrazi Confluence went at
// m3c-eldrazi-incursion's Ulamog's Dreadsire, a 10/10 with "ward—sacrifice
// a permanent with mana value 1 or greater", and each copy's controller
// paid each ward. Here seat 0 is m3c-creative-energy with Satya (its
// commander), Thought Vessel and Arcane Signet, and its copies' entries are
// the window's: `entries` each pick Dreadsire.
func copiesAtDreadsire(t *testing.T, entries ...protocol.TargetPurposeView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-ward"
	dread := creature(cardID(1), 1, "Ulamog's Dreadsire", 10, 10, func(c *protocol.CardView) {
		c.ManaCost = "{10}"
		c.Abilities = []string{"ward"}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Ward—Sacrifice a permanent with mana value 1 or greater"}}
	})
	satya := creature(cardID(2), 0, "Satya, Aetherflux Genius", 3, 5, commander(), func(c *protocol.CardView) { c.ManaCost = "{1}{U}{R}{W}" })
	vessel := artifact(cardID(3), 0, "Thought Vessel")
	vessel.ManaCost = "{2}"
	signet := artifact(cardID(4), 0, "Arcane Signet")
	signet.ManaCost = "{2}"
	bf := []protocol.CardView{dread, satya, vessel, signet}
	var cards []protocol.CardView
	var items []protocol.StackItemView
	a := []string{"remove"}
	for i, e := range entries {
		targets := []protocol.TargetPurposeView{e}
		c := spell(cardID(20+i), 0, "Eldrazi Confluence", "{2}{C}{C}")
		c.Purpose = &protocol.PurposeView{Answers: &a, Targets: &targets}
		cards = append(cards, c)
		items = append(items, protocol.StackItemView{
			ID: "item-copy-" + cardID(20+i), Kind: "spell", Controller: seatID(0).String(),
			SourceCardID: c.InstanceID, Targets: []protocol.TargetRefView{{Kind: "card", ID: dread.InstanceID}},
		})
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(bf...), withStack(cards...), withStackItems(items...), withTurn(30, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "confirm", Chooser: seatID(0).String(), Source: dread.InstanceID,
			Reason:      "Ward — sacrifice a permanent with mana value 1 or greater, or it is countered",
			AcceptLabel: "Sacrifice a permanent with mana value 1 or greater", DeclineLabel: "Let it be countered",
			AcceptSacrifices:     []string{satya.InstanceID, vessel.InstanceID, signet.InstanceID},
			AcceptSacrificeCount: 1,
		}))
	yes, no := true, false
	return input(0, v,
		choiceMove(t, 0, choiceID, "Sacrifice a permanent with mana value 1 or greater", map[string]any{"apply": yes}),
		choiceMove(t, 0, choiceID, "Let it be countered", map[string]any{"apply": no}))
}

const payWard, letCounter = "Sacrifice a permanent with mana value 1 or greater", "Let it be countered"

func shrinkEntry(n int) protocol.TargetPurposeView {
	return protocol.TargetPurposeView{Slot: 0, UntilEndOfTurn: "harm", Pump: &protocol.PumpView{Power: 3, Toughness: -n}}
}

// The window: +3/-3s that can't kill a 10/10 are not worth a permanent.
// With the switch off the bot pays, as in seed 12110300.
func TestASacrificeWardIsNotPaidForAnAnswerThatLeavesItsPick(t *testing.T) {
	in := copiesAtDreadsire(t, shrinkEntry(3), shrinkEntry(3), shrinkEntry(3))
	t.Logf("on: %v", rankAll(heuristic.DefaultConfig(), in))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != letCounter {
		t.Errorf("three +3/-3 at a 10/10: chose %q, want to let it be countered", got)
	}
	off := heuristic.DefaultConfig()
	off.WardSacrificeWeighed = false
	t.Logf("off: %v", rankAll(off, in))
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != payWard {
		t.Errorf("switch off: chose %q, want the flat payment from before #9827", got)
	}
}

// An answer that removes the ward's source is still paid for, at the
// cheapest permanent: damage enough, -X/-X enough summed over the bot's
// copies, or a plain declared removal.
func TestASacrificeWardIsPaidForAnAnswerThatRemovesItsPick(t *testing.T) {
	for name, entries := range map[string][]protocol.TargetPurposeView{
		"12 damage":         {{Slot: 0, Damage: 12}},
		"four -3s":          {shrinkEntry(3), shrinkEntry(3), shrinkEntry(3), shrinkEntry(3)},
		"a declared remove": {{Slot: 0}},
		"two -9s":           {shrinkEntry(9), shrinkEntry(9)},
	} {
		in := copiesAtDreadsire(t, entries...)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != payWard {
			t.Errorf("%s: chose %q (%v), want to pay the ward", name, got, rankAll(heuristic.DefaultConfig(), in))
		}
	}
}

// The ward guards one of the bot's items, and the wire doesn't say which:
// with four copies of -9 at a 10/10, any three still kill it, so this
// payment isn't needed (the window's s1 paid all four). A third player's
// removal at it already does the job too.
func TestASacrificeWardIsNotPaidWhenTheRestOfTheStackRemovesItsPick(t *testing.T) {
	in := copiesAtDreadsire(t, shrinkEntry(9), shrinkEntry(9), shrinkEntry(9), shrinkEntry(9))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != letCounter {
		t.Errorf("four -9s: chose %q (%v), want to let this one be countered", got, rankAll(heuristic.DefaultConfig(), in))
	}
	in = copiesAtDreadsire(t, shrinkEntry(9))
	bolt := spell(cardID(40), 2, "Bolt of Ruin", "{3}{R}")
	targets := []protocol.TargetPurposeView{{Slot: 0, Damage: 12}}
	bolt.Purpose = &protocol.PurposeView{Targets: &targets}
	in.View.Stack.Cards = append(in.View.Stack.Cards, bolt)
	in.View.StackItems = append(in.View.StackItems, protocol.StackItemView{
		ID: "item-bolt", Kind: "spell", Controller: seatID(2).String(), SourceCardID: bolt.InstanceID,
		Targets: []protocol.TargetRefView{{Kind: "card", ID: cardID(1)}},
	})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != letCounter {
		t.Errorf("a third seat's 12 damage at it: chose %q (%v), want to let it be countered", got, rankAll(heuristic.DefaultConfig(), in))
	}
}
