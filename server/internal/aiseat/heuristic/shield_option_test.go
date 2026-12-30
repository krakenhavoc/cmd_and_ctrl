package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_option_test.go is #9908's Config.ShieldOptionValue
// (shield_option.go): a team shield in hand is worth what it would save
// from a sweep.

// shieldOptionTable is seed 288205, turn 14, declare blockers: group-hug
// at 14 life holds Heroic Intervention while the last opponent, on 88
// life with `hand` cards, attacks. Each of `blockers` blocks a 6/6 and
// dies; `others` stay home.
func shieldOptionTable(t *testing.T, hand int, blockers []protocol.CardView, others ...protocol.CardView) aiseat.Input {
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

func spiderTokens() []protocol.CardView {
	var out []protocol.CardView
	for i := range 7 {
		c := creature(cardID(1+i), 0, "Spider", 1, 2)
		c.IsToken = true
		out = append(out, c)
	}
	return out
}

func shieldOptionOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ShieldOptionValue = false })
}

func TestShieldOptionValueIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().ShieldOptionValue || heuristic.BaselineConfig().ShieldOptionValue {
		t.Error("ShieldOptionValue: want on in DefaultConfig and off in BaselineConfig")
	}
}

// Seven 1/2 Spider tokens, two of them blocking, against a 5-card hand:
// the shield is kept for the sweep the five cards may hold.
func TestTeamShieldIsKeptForTheSweepItWouldSave(t *testing.T) {
	s := spiderTokens()
	in := shieldOptionTable(t, 5, s[:2], s[2:]...)
	if got := chose(t, in, decide(t, shieldOptionOff(), in)); got != "Cast Heroic Intervention" {
		t.Fatalf("with ShieldOptionValue off chose %q: the test shows nothing", got)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%s), want Heroic Intervention kept for a sweep", chose(t, in, d), d.Reason)
	}
}

// The same save with the opponent's hand empty, or with only the two
// blockers on the board: nothing worth keeping it for.
func TestTeamShieldIsSpentWhenNoSweepIsWorthMore(t *testing.T) {
	s := spiderTokens()
	for name, in := range map[string]aiseat.Input{
		"an empty hand":    shieldOptionTable(t, 0, s[:2], s[2:]...),
		"a two-card board": shieldOptionTable(t, 5, spiderTokens()[:2]),
	} {
		if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Heroic Intervention" {
			t.Errorf("%s: chose %q (%s), want the shield cast", name, chose(t, in, d), d.Reason)
		}
	}
}

// A commander among the saved, or a 5/5, is worth the card.
func TestTeamShieldIsCastForACommanderOrABigCreature(t *testing.T) {
	cmdr := creature(cardID(1), 0, "Kynaios and Tiro of Meletis", 2, 8, commander())
	cmdr.Toughness = 2
	for name, bs := range map[string][]protocol.CardView{
		"a commander": {cmdr},
		"a 5/5":       {creature(cardID(1), 0, "Beast", 5, 5)},
	} {
		in := shieldOptionTable(t, 5, bs)
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "Cast Heroic Intervention" {
			t.Errorf("%s: chose %q (%s), want the shield cast", name, got, d.Reason)
		}
	}
}

// A wrath on the stack is the sweep the shield is kept for: two Spider
// tokens under it, beside five more, against a 5-card hand.
func TestTeamShieldIsCastUnderTheSweep(t *testing.T) {
	w := spell(cardID(30), 1, "Wrath of God", "{2}{W}{W}")
	w.TypeLine = "Sorcery"
	w.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}, Answers: &[]string{"remove"}}
	item := protocol.StackItemView{ID: "item-wrath", Kind: "spell", Controller: seatID(1).String(), SourceCardID: w.InstanceID}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(heroicIntervention(cardID(20))), withLife(14)), newSeat(1, withLife(88), withHandCount(5))},
		withBattlefield(append(openPlains(2), spiderTokens()...)...), withStack(w), withStackItems(item), withTurn(14, 1, "precombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Heroic Intervention"))
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Heroic Intervention" || strings.Contains(d.Reason, "#9908") {
		t.Errorf("under Wrath of God chose %q (%s), want the shield cast", chose(t, in, d), d.Reason)
	}
}

// A save that isn't minor is never kept, however wide the board: two
// 4/4s blocking and dying beside ten more at home, against a 15-card
// hand (seed 1002 on the curated tables kept Flawless Maneuver at an
// 11.15 save).
func TestTeamShieldIsCastForASaveThatIsNotMinor(t *testing.T) {
	var beasts, home []protocol.CardView
	for i := range 2 {
		beasts = append(beasts, creature(cardID(10+i), 0, "Beast", 4, 4))
	}
	for i := range 10 {
		home = append(home, creature(cardID(60+i), 0, "Beast", 4, 4))
	}
	in := shieldOptionTable(t, 15, beasts, home...)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Heroic Intervention" {
		t.Errorf("chose %q (%s), want the shield cast", chose(t, in, d), d.Reason)
	}
}
