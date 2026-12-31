package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_saver_test.go is #10371, read under Config.PriceWastedTargets:
// a cast's pick at an opponent's creature that the opponent's untapped
// Mother of Runes can shield removes nothing.

// mother is seat's Mother of Runes, as the wire carries her to an
// opponent: a {T} activation whose declared purpose gives a creature
// seat controls protection until end of turn. shields lists her legal
// targets.
func mother(id string, seat int, shields []string, opts ...cardOpt) protocol.CardView {
	c := creature(id, seat, "Mother of Runes", 1, 1, opts...)
	c.TypeLine = "Creature — Human Cleric"
	c.ManaCost = "{W}"
	c.Colors = []string{"W"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Label:        "{T}: Target creature you control gains protection from the color of your choice until end of turn.",
		TapCost:      true,
		TargetMode:   "creature",
		LegalTargets: &protocol.LegalTargetsView{Cards: shields, Min: 1, Max: 1},
		Purpose: &protocol.PurposeView{
			Targets: &[]protocol.TargetPurposeView{{UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Keywords: []string{"protection"}}}},
			Answers: &[]string{"protect"},
		},
	}}
	return c
}

// myGrasp is the bot's Infernal Grasp: a black instant that declares only
// that it removes.
func blackGrasp(id string, colors ...string) protocol.CardView {
	c := spell(id, 0, "Infernal Grasp", "{1}{B}")
	c.Colors = colors
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// motherTable is seed 19390003 seq 1323 cut to the pick: seat 1 has Lyra
// Dawnbringer beside Mother of Runes; seat 2, when bear is set, a Bear.
// The bot (seat 0) holds Grasp in its own main phase.
func motherTable(t *testing.T, grasp protocol.CardView, bear bool, momOpts ...cardOpt) (aiseat.Input, string, string) {
	t.Helper()
	lyra := creature(cardID(1), 1, "Lyra Dawnbringer", 5, 5, keywords("flying", "first strike", "lifelink"))
	lyra.Colors = []string{"W"}
	lyra.ManaCost = "{3}{W}{W}"
	mom := mother(cardID(2), 1, []string{cardID(1), cardID(2)}, momOpts...)
	bf := []protocol.CardView{lyra, mom}
	seats := []protocol.PlayerView{newSeat(0, withHand(grasp)), newSeat(1)}
	if bear {
		bf = append(bf, creature(cardID(3), 2, "Bear", 3, 3))
		seats = append(seats, newSeat(2))
	}
	v := newView(seats, withBattlefield(append(bf, manaLands(3, 0, 100)...)...), withTurn(7, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, grasp.InstanceID, "Grasp Lyra", cardTarget(lyra.InstanceID)),
		castMove(t, 0, grasp.InstanceID, "Grasp Mother", cardTarget(mom.InstanceID))}
	if bear {
		moves = append(moves, castMove(t, 0, grasp.InstanceID, "Grasp the Bear", cardTarget(cardID(3))))
	}
	return input(0, v, moves...), "Grasp Lyra", "Grasp Mother"
}

// With a Bear at another seat, the removal goes there, not into Mother.
// With the price off it goes at Lyra, and fizzles.
func TestRemovalAvoidsWhatAnUntappedMotherOfRunesShields(t *testing.T) {
	in, _, _ := motherTable(t, blackGrasp(cardID(20), "B"), true)
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Grasp the Bear" {
		t.Errorf("the heuristic chose %q, want the Bear that Mother can't shield", got)
	}
	if got := chose(t, in, decide(t, noWastedTargets(), in)); got != "Grasp Lyra" {
		t.Errorf("with PriceWastedTargets off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With only Mother's controller to point at, the removal is kept: every
// pick is one she shields (seed 19390003's three fizzled Grasps).
func TestRemovalIsKeptWhileMotherOfRunesCanShieldEveryPick(t *testing.T) {
	in, lyra, mom := motherTable(t, blackGrasp(cardID(20), "B"), false)
	for _, label := range []string{lyra, mom} {
		if on, off := rankValue(t, noHoldRemoval(), in, label), rankValue(t, noWastedTargets(), in, label); !(on < off) {
			t.Errorf("%s priced %.3f, want below the old %.3f", label, on, off)
		}
	}
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep the removal", got)
	}
}

// Mother can't shield once she is tapped, or while she is summoning sick:
// the removal goes at Lyra.
func TestRemovalGoesWhenMotherOfRunesCantAnswer(t *testing.T) {
	for name, opt := range map[string]cardOpt{"tapped": tapped(), "summoning sick": sick()} {
		in, lyra, _ := motherTable(t, blackGrasp(cardID(20), "B"), false, opt)
		if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != lyra {
			t.Errorf("Mother %s: the heuristic chose %q, want %q", name, got, lyra)
		}
	}
}

// Protection from a colour doesn't stop a colourless spell.
func TestColourlessRemovalIgnoresMotherOfRunes(t *testing.T) {
	in, lyra, _ := motherTable(t, blackGrasp(cardID(20)), false)
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != lyra {
		t.Errorf("the heuristic chose %q, want %q: protection from a colour can't stop a colourless spell", got, lyra)
	}
}

// The default policy's own config has the read on.
func TestRemovalSaverReadRidesPriceWastedTargets(t *testing.T) {
	if !heuristic.DefaultConfig().PriceWastedTargets {
		t.Fatal("PriceWastedTargets is off in DefaultConfig; #10371's read rides it")
	}
}
