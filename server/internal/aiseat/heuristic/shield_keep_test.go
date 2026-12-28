package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_keep_test.go is #9908's Config.KeepShields (shield_keep.go).

// shieldKeepTable is seed 288205, turn 14, declare blockers: group-hug
// at 14 life holds Heroic Intervention while the last opponent, on 88
// life with `hand` cards, attacks. Each of `blockers` blocks a 6/6 and
// dies; `others` stay home.
func shieldKeepTable(t *testing.T, hand int, blockers []protocol.CardView, others ...protocol.CardView) aiseat.Input {
	t.Helper()
	board := append(openPlains(2), others...)
	for i := range blockers {
		atk := creature(cardID(30+i), 1, "Elemental", 6, 6, attacking(0))
		blockers[i].BlockingTarget = atk.InstanceID
		board = append(board, atk, blockers[i])
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(heroicIntervention(cardID(20))), withLife(14)), newSeat(1, withLife(88), withHandCount(hand))},
		withBattlefield(board...), withTurn(14, 1, "declare_blockers"))
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Heroic Intervention"))
}

func spiders() []protocol.CardView {
	var out []protocol.CardView
	for i := range 7 {
		c := creature(cardID(1+i), 0, "Spider", 1, 2)
		c.IsToken = true
		out = append(out, c)
	}
	return out
}

func keepShieldsOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.KeepShields = false })
}

// Seven 1/2 Spider tokens, two of them blocking, against a 5-card hand:
// the save is about 3.8, as the game's log priced it (+2.56 less the
// card), and the shield is kept.
func TestTeamShieldIsKeptForAMinorSave(t *testing.T) {
	s := spiders()
	in := shieldKeepTable(t, 5, s[:2], s[2:]...)
	if got := chose(t, in, decide(t, keepShieldsOff(), in)); got != "Cast Heroic Intervention" {
		t.Fatalf("with KeepShields off chose %q: the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%s), want Heroic Intervention kept for a bigger save", chose(t, in, d), d.Reason)
	}
}

// The same save with the opponent's hand empty: nothing is coming that
// it could be kept for.
func TestTeamShieldIsCastWhenNoCardsAreLeft(t *testing.T) {
	s := spiders()
	in := shieldKeepTable(t, 0, s[:2], s[2:]...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Heroic Intervention" {
		t.Errorf("chose %q, want the shield cast against an empty hand", got)
	}
}

// A commander among the saved, or a 5/5, is worth the card.
func TestTeamShieldIsCastForACommanderOrABigSave(t *testing.T) {
	cmdr := creature(cardID(1), 0, "Kynaios and Tiro of Meletis", 2, 8, commander())
	cmdr.Toughness = 2
	for name, bs := range map[string][]protocol.CardView{
		"a commander": {cmdr},
		"a 5/5":       {creature(cardID(1), 0, "Beast", 5, 5)},
	} {
		in := shieldKeepTable(t, 5, bs)
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "Cast Heroic Intervention" {
			t.Errorf("%s: chose %q (%s), want the shield cast", name, got, d.Reason)
		}
		if strings.Contains(d.Reason, "#9908") {
			t.Errorf("%s: reason %q", name, d.Reason)
		}
	}
}

func TestKeepShieldsIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().KeepShields || !heuristic.DefaultConfig().KeepShields {
		t.Error("KeepShields: want on in DefaultConfig and off in BaselineConfig")
	}
}

// A wrath on the stack is the card the shield is kept for: two Spider
// tokens under it, against a 5-card hand, still get the shield.
func TestTeamShieldIsCastUnderASweepEvenForAMinorSave(t *testing.T) {
	w := spell(cardID(30), 1, "Wrath of God", "{2}{W}{W}")
	w.TypeLine = "Sorcery"
	w.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}, Answers: &[]string{"remove"}}
	item := protocol.StackItemView{ID: "item-wrath", Kind: "spell", Controller: seatID(1).String(), SourceCardID: w.InstanceID}
	s := spiders()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(heroicIntervention(cardID(20))), withLife(14)), newSeat(1, withLife(88), withHandCount(5))},
		withBattlefield(append(openPlains(2), s[:2]...)...), withStack(w), withStackItems(item), withTurn(14, 1, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Heroic Intervention"))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Heroic Intervention" {
		t.Errorf("under Wrath of God chose %q (%s), want the shield cast", chose(t, in, d), d.Reason)
	}
}
