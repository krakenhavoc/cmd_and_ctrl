package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_sweep_test.go pins #7070's Config.PriceStackSweeps: removal at a
// permanent a declared sweep on the stack is about to take.

func noStackSweeps() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceStackSweeps = false
	return heuristic.NewWithConfig(c)
}

// mortifyUnder is 56601 A round 13 in small: the bot (seat 0) has its own
// sweep on the stack and holds Mortify; seat 1 has a big creature and an
// enchantment.
func mortifyUnder(t *testing.T, sweep protocol.CardView, item protocol.StackItemView, cards ...protocol.CardView) (protocol.GameView, string) {
	t.Helper()
	return removalUnder(t, "Mortify", "Instant", sweep, item, cards...)
}

// removalUnder is mortifyUnder with the removal spell's name and type.
func removalUnder(t *testing.T, name, typeLine string, sweep protocol.CardView, item protocol.StackItemView, cards ...protocol.CardView) (protocol.GameView, string) {
	t.Helper()
	mortify := spell(cardID(20), 0, name, "{1}{W}{B}")
	mortify.TypeLine = typeLine
	mortify.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(mortify)), newSeat(1), newSeat(2)},
		withBattlefield(append(cards, manaLands(3, 0, 100)...)...),
		withStack(sweep), withStackItems(item),
		withTurn(5, 0, "precombat_main"),
	)
	return v, mortify.InstanceID
}

// With its own Wrath of God on the stack, Mortify goes at Doubling Season
// rather than at the creature the Wrath already destroys.
func TestMortifyLeavesTheCreatureItsWrathKills(t *testing.T) {
	anomaly := creature(cardID(1), 1, "Benthic Anomaly", 6, 6)
	anomaly.ManaCost = "{5}{U}{U}"
	season := enchantment(cardID(2), 1, "Doubling Season", "{4}{G}")
	wrath := sorcery(cardID(9), 0, "Wrath of God", "{2}{W}{W}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	item := protocol.StackItemView{ID: "w", Kind: "spell", Controller: seatID(0).String(), SourceCardID: wrath.InstanceID}
	v, mine := mortifyUnder(t, wrath, item, anomaly, season)
	atAnomaly := "Cast Mortify targeting Benthic Anomaly"
	atSeason := "Cast Mortify targeting Doubling Season"
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, atAnomaly, cardTarget(anomaly.InstanceID)),
		castMove(t, 0, mine, atSeason, cardTarget(season.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atSeason {
		t.Errorf("the heuristic chose %q, want %q", got, atSeason)
	}
	if got := chose(t, in, decide(t, noStackSweeps(), in)); got != atAnomaly {
		t.Errorf("with PriceStackSweeps off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Austere Command's "creatures with mana value 4 or greater" mode, the
// one chosen: removal skips the mana value 5 creature it destroys and
// still takes the mana value 3 one.
func TestRemovalSkipsWhatAustereCommandsChosenModeTakes(t *testing.T) {
	konrad := creature(cardID(1), 1, "Syr Konrad, the Grim", 7, 7)
	konrad.ManaCost = "{3}{B}{B}"
	small := creature(cardID(2), 1, "Ogre", 6, 6)
	small.ManaCost = "{2}{R}"
	austere := sorcery(cardID(9), 0, "Austere Command", "{4}{W}{W}", nil)
	austere.Modes = &protocol.ModeSpecView{Min: 2, Max: 2, Options: []protocol.ModeOptionView{
		{Label: "Destroy all artifacts.", Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "artifacts", How: "destroy"}}},
		{Label: "Destroy all enchantments.", Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "enchantments", How: "destroy"}}},
		{Label: "Destroy all creatures with mana value 3 or less.", Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures_mana_value_3_or_less", How: "destroy"}}},
		{Label: "Destroy all creatures with mana value 4 or greater.", Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures_mana_value_4_or_greater", How: "destroy"}}},
	}}
	item := protocol.StackItemView{ID: "a", Kind: "spell", Controller: seatID(0).String(), SourceCardID: austere.InstanceID, Modes: []int{0, 3}}
	// A sorcery, so hold_removal.go's instant hold stays out of it.
	v, mine := removalUnder(t, "Feed the Swarm", "Sorcery", austere, item, konrad, small)
	atKonrad := "Cast Feed the Swarm targeting Syr Konrad, the Grim"
	atOgre := "Cast Feed the Swarm targeting Ogre"
	build := func(v protocol.GameView) aiseat.Input {
		return input(0, v, passMove(0),
			castMove(t, 0, mine, atKonrad, cardTarget(konrad.InstanceID)),
			castMove(t, 0, mine, atOgre, cardTarget(small.InstanceID)))
	}
	in := build(v)
	if got, off := rankValue(t, heuristic.New(), in, atKonrad), rankValue(t, noStackSweeps(), in, atKonrad); got >= 1 || off < 10 {
		t.Errorf("removal at a creature the chosen mode destroys priced %.3f (%.3f with the switch off), want under 1", got, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, noStackSweeps(), in)); got != atKonrad {
		t.Errorf("with PriceStackSweeps off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// The other small-creature mode leaves Konrad and takes the Ogre.
	v.StackItems[0].Modes = []int{0, 2}
	in = build(v)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atKonrad {
		t.Errorf("with the mana value 3 mode the heuristic chose %q, want %q", got, atKonrad)
	}
}

// A bounce sweep takes half a card (it comes back): the price is scaled,
// not zeroed.
func TestABounceSweepScalesTheRemovalPrice(t *testing.T) {
	anomaly := creature(cardID(1), 1, "Benthic Anomaly", 6, 6)
	rift := sorcery(cardID(9), 2, "Evacuation", "{3}{U}{U}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "bounce"}})
	item := protocol.StackItemView{ID: "e", Kind: "spell", Controller: seatID(2).String(), SourceCardID: rift.InstanceID}
	v, mine := mortifyUnder(t, rift, item, anomaly)
	label := "Cast Mortify targeting Benthic Anomaly"
	in := input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(anomaly.InstanceID)))
	on := rankValue(t, heuristic.New(), in, label)
	off := rankValue(t, noStackSweeps(), in, label)
	if !(on > 0 && on < off) {
		t.Errorf("Mortify under a bounce sweep priced %.3f, want above 0 and below %.3f", on, off)
	}
}
