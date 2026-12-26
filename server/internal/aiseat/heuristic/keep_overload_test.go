package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_overload_test.go is #8438's Config.KeepOverloadAnswers, cut down
// from bot165's seed 165101: Cyclonic Rift at an opponent's Sol Ring on
// turn 2 beside three other instant answers, and Vandalblast at a mana
// rock beside Pongify.

func noKeepOverloads() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepOverloadAnswers = false
	return heuristic.NewWithConfig(c)
}

// overloadCard is a removal card whose overload declares a one-sided
// sweep of matches, typed typeLine.
func overloadCard(id, name, typeLine, cost, overload, matches, how string) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = typeLine
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	c.AlternativeCosts = []protocol.AlternativeCostView{{
		Key: "overload", Label: "Overload " + overload, ManaCost: overload,
		Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: matches, How: how, OpponentsOnly: true}},
	}}
	return c
}

// instantAnswerCard is a Path to Exile-like instant that removes its pick.
func instantAnswerCard(id, name string) protocol.CardView {
	c := spell(id, 0, name, "{W}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// overloadKeepTable is the bot's own postcombat main phase on turn 2 with
// card and extra in hand, aimed at seat 1's target, six cards in each
// opponent's hand.
func overloadKeepTable(t *testing.T, card, target protocol.CardView, extra ...protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	hand := append([]protocol.CardView{card}, extra...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(6)), newSeat(2, withHandCount(6))},
		withBattlefield(append([]protocol.CardView{target}, manaLands(2, 0, 100)...)...),
		withTurn(2, 0, "postcombat_main"),
	)
	label := card.Name + " at the " + target.Name
	return input(0, v, passMove(0), castMove(t, 0, card.InstanceID, label, cardTarget(target.InstanceID))), label
}

func TestAnOverloadCardKeepsItsSingleTargetModeOnItsOwnBar(t *testing.T) {
	rift := overloadCard(cardID(20), "Cyclonic Rift", "Instant", "{1}{U}", "{6}{U}", "nonland_permanents", "bounce")
	blast := overloadCard(cardID(20), "Vandalblast", "Sorcery", "{R}", "{4}{R}", "artifacts", "destroy")
	answers := []protocol.CardView{instantAnswerCard(cardID(21), "Path to Exile"), instantAnswerCard(cardID(22), "Infernal Grasp"), instantAnswerCard(cardID(23), "Utter End")}
	big := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	for _, tc := range []struct {
		name   string
		card   protocol.CardView
		target protocol.CardView
		extra  []protocol.CardView
		keep   bool
	}{
		{"Rift at a Sol Ring beside three answers", rift, solRing(cardID(1), 1), answers, true},
		{"Vandalblast at a Sol Ring beside Pongify", blast, solRing(cardID(1), 1), answers[:1], true},
		{"Vandalblast at a 6/6 flyer beside Pongify", blast, big, answers[:1], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := overloadKeepTable(t, tc.card, tc.target, tc.extra...)
			off := chose(t, in, decide(t, noKeepOverloads(), in))
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.keep {
				if off != label {
					t.Fatalf("with KeepOverloadAnswers off the heuristic chose %q, want %q: the test shows nothing", off, label)
				}
				if got != "Pass priority" {
					t.Errorf("chose %q (%q), want the overload card kept", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
	if heuristic.BaselineConfig().KeepOverloadAnswers {
		t.Fatal("baseline must share the keep bar as before")
	}
}
