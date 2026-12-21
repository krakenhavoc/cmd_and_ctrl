package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func flatRedirects() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceRedirectChoices = false
	return heuristic.NewWithConfig(c)
}

// #6764: round 13's free Deflecting Swat at an opponent's Unexplained
// Absence aimed at the bot's own creature left the target unchanged, the
// enumerator's first answer, so the cast did nothing. The new target goes
// on the opponent's creature.
func TestDeflectingSwatTurnsTheRemovalOnAnOpponent(t *testing.T) {
	mine := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	theirs := creature(cardID(3), 1, "Serra Angel", 4, 4)
	absence := spell("absence", 1, "Unexplained Absence", "{W}{W}")
	item := protocol.StackItemView{
		ID: "absence", Kind: "spell", Controller: seatID(1).String(), SourceCardID: "absence",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: mine.InstanceID}},
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mine, theirs), withStack(absence), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "swat", Kind: "retarget", Chooser: seatID(0).String(),
			Reason:       "Deflecting Swat — choose a new target",
			PickTarget:   &protocol.LegalTargetsView{Min: 0, Max: 1, Cards: []string{theirs.InstanceID}},
			RetargetItem: "absence",
		}))
	in := input(0, v,
		choiceMove(t, 0, "swat", "leave the target unchanged", map[string]any{"targets": []any{}}),
		choiceMove(t, 0, "swat", "Serra Angel", map[string]any{"targets": []any{map[string]any{"kind": "card", "id": theirs.InstanceID}}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Serra Angel" {
		t.Errorf("the heuristic chose %q, want the removal turned on the opponent's Serra Angel", got)
	}
	if got := chose(t, in, decide(t, flatRedirects(), in)); got != "leave the target unchanged" {
		t.Errorf("with PriceRedirectChoices off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// The other way round: an opponent's removal already aimed at another
// opponent's creature stays there rather than coming back at the bot.
func TestDeflectingSwatLeavesAnOpponentsRemovalOnAnOpponent(t *testing.T) {
	mine := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	theirs := creature(cardID(3), 1, "Serra Angel", 4, 4)
	absence := spell("absence", 1, "Unexplained Absence", "{W}{W}")
	item := protocol.StackItemView{
		ID: "absence", Kind: "spell", Controller: seatID(1).String(), SourceCardID: "absence",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: theirs.InstanceID}},
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mine, theirs), withStack(absence), withStackItems(item),
		withTurn(5, 1, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "swat", Kind: "retarget", Chooser: seatID(0).String(),
			Reason:       "Deflecting Swat — choose a new target",
			PickTarget:   &protocol.LegalTargetsView{Min: 0, Max: 1, Cards: []string{mine.InstanceID}},
			RetargetItem: "absence",
		}))
	in := input(0, v,
		choiceMove(t, 0, "swat", "Edgar Markov", map[string]any{"targets": []any{map[string]any{"kind": "card", "id": mine.InstanceID}}}),
		choiceMove(t, 0, "swat", "leave the target unchanged", map[string]any{"targets": []any{}}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "leave the target unchanged" {
		t.Errorf("the heuristic chose %q, want the removal left on the opponent's creature", got)
	}
}

// #6764: Merrow Reejerey's "tap or untap that permanent" answered "Tap it"
// 10 times out of 10. The bot's own permanent is untapped and an
// opponent's tapped.
func TestMerrowReejereyUntapsItsOwnAndTapsTheirs(t *testing.T) {
	for _, tc := range []struct {
		controller int
		want       string
	}{{1, "Tap it"}, {0, "Untap it"}} {
		subject := land(cardID(2), tc.controller, tapped(), func(c *protocol.CardView) { c.Name = "Island"; c.TypeLine = "Basic Land — Island" })
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(subject), withTurn(6, 0, "precombat_main"),
			withChoice(protocol.PendingChoiceView{
				ID: "tap", Kind: "option_pick", Chooser: seatID(0).String(),
				Reason:      "Merrow Reejerey — tap or untap that permanent",
				Subject:     &subject,
				PickOptions: []protocol.PickOptionView{{Label: "Tap it"}, {Label: "Untap it"}},
			}))
		in := input(0, v,
			choiceMove(t, 0, "tap", "Tap it", map[string]any{"option_index": 0}),
			choiceMove(t, 0, "tap", "Untap it", map[string]any{"option_index": 1}),
		)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("seat %d's Island: the heuristic chose %q, want %q", tc.controller, got, tc.want)
		}
	}
	// Off, the bot's own Island is tapped as before.
	subject := land(cardID(2), 0, tapped(), func(c *protocol.CardView) { c.Name = "Island" })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(subject), withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "tap", Kind: "option_pick", Chooser: seatID(0).String(),
			Reason:      "Merrow Reejerey — tap or untap that permanent",
			Subject:     &subject,
			PickOptions: []protocol.PickOptionView{{Label: "Tap it"}, {Label: "Untap it"}},
		}))
	in := input(0, v,
		choiceMove(t, 0, "tap", "Tap it", map[string]any{"option_index": 0}),
		choiceMove(t, 0, "tap", "Untap it", map[string]any{"option_index": 1}),
	)
	if got := chose(t, in, decide(t, flatRedirects(), in)); got != "Tap it" {
		t.Errorf("with PriceRedirectChoices off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// swatInHand is the bot's Deflecting Swat, declared as the catalog
// declares it: an answer that protects and removes, whose one target is
// a spell or ability whose targets it changes.
func swatInHand(redirects bool) protocol.CardView {
	c := spell(cardID(9), 0, "Deflecting Swat", "{2}{R}")
	answers := []string{"protect", "remove"}
	c.Purpose = &protocol.PurposeView{Answers: &answers}
	if redirects {
		c.Purpose.Targets = &[]protocol.TargetPurposeView{{Slot: 0, Redirects: true}}
	}
	return c
}

// #6764: round 13's logs had Deflecting Swat cast at an opponent's
// Damnation (+29.26), which has no target to change: priced as a counter
// of the wipe. A declared redirect of an item with no targets does
// nothing, so the bot keeps the Swat.
func TestDeflectingSwatIsNotCastAtASpellWithNoTargets(t *testing.T) {
	mine := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	damnation := spell("damnation", 1, "Damnation", "{2}{B}{B}")
	damnation.TypeLine = "Sorcery"
	damnation.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	item := protocol.StackItemView{ID: "damnation", Kind: "spell", Controller: seatID(1).String(), SourceCardID: "damnation"}
	for _, tc := range []struct {
		redirects bool
		want      string
	}{{true, "Pass priority"}, {false, "Cast Deflecting Swat targeting Damnation"}} {
		swat := swatInHand(tc.redirects)
		v := newView([]protocol.PlayerView{newSeat(0, withHand(swat)), newSeat(1)},
			withBattlefield(append(lands(3), mine)...), withStack(damnation), withStackItems(item),
			withTurn(7, 1, "precombat_main"))
		in := input(0, v, passMove(0), castMove(t, 0, swat.InstanceID, "Cast Deflecting Swat targeting Damnation", cardTarget("damnation")))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("redirect declared %v: chose %q, want %q", tc.redirects, got, tc.want)
		}
	}
}

// The same Swat at an opponent's removal aimed at the bot's creature is
// still cast: moving it saves the creature.
func TestDeflectingSwatIsCastAtRemovalOnItsCreature(t *testing.T) {
	mine := creature(cardID(2), 0, "Edgar Markov", 4, 4)
	theirs := creature(cardID(3), 1, "Serra Angel", 4, 4)
	absence := spell("absence", 1, "Unexplained Absence", "{W}{W}")
	item := protocol.StackItemView{
		ID: "absence", Kind: "spell", Controller: seatID(1).String(), SourceCardID: "absence",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: mine.InstanceID}},
	}
	swat := swatInHand(true)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(swat)), newSeat(1)},
		withBattlefield(append(lands(3), mine, theirs)...), withStack(absence), withStackItems(item),
		withTurn(7, 1, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, swat.InstanceID, "Cast Deflecting Swat targeting Unexplained Absence", cardTarget("absence")))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Deflecting Swat targeting Unexplained Absence" {
		t.Errorf("chose %q, want the Swat cast to save Edgar Markov", got)
	}
}
