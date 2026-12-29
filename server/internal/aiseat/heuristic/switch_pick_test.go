package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// switch_pick_test.go covers Config.PriceSwitchPicks (#7295): a power
// and toughness switch is priced by what it does to each creature.
// #3615's judged29 (judged-ccb83300-643-s2) saw Inversion Behemoth
// switch its own summoning-sick Ulalek and itself with an opponent's
// 4/4, leaving them 5/2 and 9/2 for nothing.

const behemothRow = "Inversion Behemoth — switch the power and toughness of any number of target creatures"

func switchPickFlat() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceSwitchPicks = false
	return heuristic.NewWithConfig(c)
}

func TestSwitchPickSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceSwitchPicks || !heuristic.DefaultConfig().PriceSwitchPicks {
		t.Error("want PriceSwitchPicks on in DefaultConfig and off in BaselineConfig")
	}
}

// switchPick offers every answer in answers (each a list of names) over
// the board and returns the label of the one the policy picks.
func switchPick(t *testing.T, pol *heuristic.Policy, board []protocol.CardView, answers ...[]string) string {
	t.Helper()
	return switchPickWith(t, pol, board, nil, answers...)
}

// switchPickWith is switchPick with the view changed by mut first.
func switchPickWith(t *testing.T, pol *heuristic.Policy, board []protocol.CardView, mut func(*protocol.GameView), answers ...[]string) string {
	t.Helper()
	behemoth := board[0]
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...),
		withTurn(16, 0, "begin_combat"),
		withChoice(protocol.PendingChoiceView{
			ID: "switch", Kind: "pick_target", Chooser: seatID(0).String(), Reason: behemothRow,
			Source: behemoth.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 0, Max: 0},
		}))
	if mut != nil {
		mut(&v)
	}
	byName := map[string]string{}
	for _, c := range board {
		byName[c.Name] = c.InstanceID
	}
	var moves []legal.Move
	for _, names := range answers {
		targets := []map[string]string{}
		label := "switch"
		for _, n := range names {
			targets = append(targets, cardTarget(byName[n]))
			label += " " + n
		}
		if len(names) == 0 {
			label = "switch nothing"
		}
		moves = append(moves, choiceMove(t, 0, "switch", label, map[string]any{"targets": targets}))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, pol, in))
}

// judged-ccb83300-643-s2: both of the bot's creatures are summoning
// sick, so switching them gains nothing; the opponent's 4/4 does not
// die. No target, or the Elemental alone, is right; never the bot's own.
func TestTheSwitchLeavesSickCreaturesAlone(t *testing.T) {
	behemoth := creature(cardID(1), 0, "Inversion Behemoth", 2, 9, sick())
	ulalek := creature(cardID(2), 0, "Ulalek, Fused Atrocity", 2, 5, sick())
	elemental := creature(cardID(3), 1, "Elemental", 4, 4)
	board := []protocol.CardView{behemoth, ulalek, elemental}
	answers := [][]string{
		{}, {"Elemental"},
		{"Inversion Behemoth", "Ulalek, Fused Atrocity", "Elemental"},
		{"Inversion Behemoth", "Ulalek, Fused Atrocity"},
		{"Ulalek, Fused Atrocity", "Elemental"},
	}
	got := switchPick(t, heuristic.New(), board, answers...)
	if got != "switch nothing" && got != "switch Elemental" {
		t.Errorf("chose %q, want no target or the Elemental alone", got)
	}
	if off := switchPick(t, switchPickFlat(), board, answers...); off == "switch nothing" || off == "switch Elemental" {
		t.Errorf("with PriceSwitchPicks off it chose %q; the test no longer shows the difference", off)
	}
}

// A creature that can still attack and is tougher than it is strong is
// switched for the attack; an opponent's 0-power creature dies to it.
func TestTheSwitchTakesAnAttackAndAKill(t *testing.T) {
	behemoth := creature(cardID(1), 0, "Inversion Behemoth", 2, 9)
	wall := creature(cardID(2), 1, "Wall of Roots", 0, 5, keywords("defender"))
	elemental := creature(cardID(3), 1, "Elemental", 4, 4)
	board := []protocol.CardView{behemoth, wall, elemental}
	got := switchPick(t, heuristic.New(), board,
		[]string{}, []string{"Elemental"}, []string{"Inversion Behemoth"},
		[]string{"Inversion Behemoth", "Wall of Roots"}, []string{"Inversion Behemoth", "Wall of Roots", "Elemental"})
	if got != "switch Inversion Behemoth Wall of Roots" {
		t.Errorf("chose %q, want the Behemoth (9 power to attack with) and the Wall (dies)", got)
	}
}

// A creature with no power dies to its own switch.
func TestTheSwitchDoesNotKillItsOwnCreature(t *testing.T) {
	behemoth := creature(cardID(1), 0, "Inversion Behemoth", 2, 9, sick())
	wall := creature(cardID(2), 0, "Wall of Roots", 0, 5, keywords("defender"))
	got := switchPick(t, heuristic.New(), []protocol.CardView{behemoth, wall},
		[]string{"Wall of Roots"}, []string{})
	if got != "switch nothing" {
		t.Errorf("chose %q, want its own Wall left alone", got)
	}
}

// #10014 (judged131, seed 13110400, round 5): two Behemoths that can
// both attack, and the first one's trigger already announced at the
// first Behemoth. The second trigger switches the other one; on develop
// it took the same one too, and the two switches cancelled.
func TestASecondSwitchDoesNotUndoTheFirst(t *testing.T) {
	first := creature(cardID(1), 0, "Inversion Behemoth", 2, 9)
	second := creature(cardID(2), 0, "Other Behemoth", 2, 9)
	// It attacked last turn: no blocker for a 9/2 (SwitchReadsBlockers).
	elemental := creature(cardID(3), 1, "Elemental", 4, 4, tapped())
	board := []protocol.CardView{second, first, elemental}
	pending := func(v *protocol.GameView) {
		v.PendingTriggers = []protocol.StackItemView{{
			ID: "first", Kind: "triggered", Controller: seatID(0).String(), SourceCardID: first.InstanceID, Label: behemothRow,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: first.InstanceID}},
		}}
	}
	answers := [][]string{{}, {"Inversion Behemoth"}, {"Other Behemoth"}, {"Elemental"}}
	if got := switchPickWith(t, heuristic.New(), board, pending, answers...); got != "switch Other Behemoth" {
		t.Errorf("chose %q, want the Behemoth no switch is pending at", got)
	}
	// With only the switched Behemoth to pick, no target beats undoing it.
	if got := switchPickWith(t, heuristic.New(), board, pending, []string{}, []string{"Inversion Behemoth"}); got != "switch nothing" {
		t.Errorf("chose %q, want no target over switching it back", got)
	}
	// Without the pending switch both Behemoths are worth the same.
	if got := switchPick(t, heuristic.New(), board, []string{}, []string{"Inversion Behemoth"}); got != "switch Inversion Behemoth" {
		t.Errorf("with nothing pending chose %q", got)
	}
	// An opponent's switch at it does not count.
	opp := func(v *protocol.GameView) {
		pending(v)
		v.PendingTriggers[0].Controller = seatID(1).String()
	}
	if got := switchPickWith(t, heuristic.New(), board, opp, []string{}, []string{"Inversion Behemoth"}); got != "switch Inversion Behemoth" {
		t.Errorf("with an opponent's switch pending chose %q", got)
	}
	c := heuristic.DefaultConfig()
	c.SwitchReadsPending = false
	if got := switchPickWith(t, heuristic.NewWithConfig(c), board, pending, []string{}, []string{"Inversion Behemoth"}); got != "switch Inversion Behemoth" {
		t.Errorf("with SwitchReadsPending off chose %q; the test no longer shows the difference", got)
	}
	if heuristic.BaselineConfig().SwitchReadsPending || !heuristic.DefaultConfig().SwitchReadsPending {
		t.Error("want SwitchReadsPending on in DefaultConfig and off in BaselineConfig")
	}
}

// The same replay with both Behemoths switched: each attacked as a 9/2
// into a 2-power blocker and died. A switch that leaves the attacker to
// die to an untapped blocker gains nothing.
func TestTheSwitchReadsTheBlockers(t *testing.T) {
	behemoth := creature(cardID(1), 0, "Inversion Behemoth", 2, 9)
	ballista := creature(cardID(3), 1, "Walking Ballista", 2, 2)
	answers := [][]string{{}, {"Inversion Behemoth"}}
	board := []protocol.CardView{behemoth, ballista}
	if got := switchPick(t, heuristic.New(), board, answers...); got != "switch nothing" {
		t.Errorf("chose %q with a 2-power blocker up, want no switch", got)
	}
	c := heuristic.DefaultConfig()
	c.SwitchReadsBlockers = false
	if got := switchPick(t, heuristic.NewWithConfig(c), board, answers...); got != "switch Inversion Behemoth" {
		t.Errorf("with SwitchReadsBlockers off chose %q; the test no longer shows the difference", got)
	}
	// A 1-power blocker doesn't kill the 9/2, and a tapped one can't block.
	ballista.Power = 1
	if got := switchPick(t, heuristic.New(), []protocol.CardView{behemoth, ballista}, answers...); got != "switch Inversion Behemoth" {
		t.Errorf("chose %q against a 1-power blocker", got)
	}
	ballista.Power, ballista.Tapped = 2, true
	if got := switchPick(t, heuristic.New(), []protocol.CardView{behemoth, ballista}, answers...); got != "switch Inversion Behemoth" {
		t.Errorf("chose %q against a tapped blocker", got)
	}
	// Deathtouch kills it at any toughness.
	ballista.Power, ballista.Tapped = 1, false
	ballista.Abilities = []string{"deathtouch"}
	if got := switchPick(t, heuristic.New(), []protocol.CardView{behemoth, ballista}, answers...); got != "switch nothing" {
		t.Errorf("chose %q against a deathtouch blocker", got)
	}
	if heuristic.BaselineConfig().SwitchReadsBlockers || !heuristic.DefaultConfig().SwitchReadsBlockers {
		t.Error("want SwitchReadsBlockers on in DefaultConfig and off in BaselineConfig")
	}
}
