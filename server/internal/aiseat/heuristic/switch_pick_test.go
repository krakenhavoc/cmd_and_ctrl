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
	behemoth := board[0]
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...),
		withTurn(16, 0, "begin_combat"),
		withChoice(protocol.PendingChoiceView{
			ID: "switch", Kind: "pick_target", Chooser: seatID(0).String(), Reason: behemothRow,
			Source: behemoth.InstanceID, PickTarget: &protocol.LegalTargetsView{Min: 0, Max: 0},
		}))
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
