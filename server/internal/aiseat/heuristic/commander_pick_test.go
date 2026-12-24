package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_pick_test.go covers Config.CommanderPickByRecast (#6719): the
// target of the bot's own trigger prices an opposing commander at its
// recast, not at the cap a removal spell has.

func commanderPickCap() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CommanderPickByRecast = false
	return heuristic.NewWithConfig(c)
}

// exilePrompt is Bronzebeak Foragers' prompt over seat 1's permanents.
func exilePrompt(t *testing.T, players []string, picks ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "exile"
	src := creature(cardID(1), 0, "Bronzebeak Foragers", 3, 4)
	bf := []protocol.CardView{src}
	var ids []string
	var moves []legal.Move
	for _, c := range picks {
		bf = append(bf, c)
		ids = append(ids, c.InstanceID)
		moves = append(moves, choiceMove(t, 0, choiceID, c.Name, map[string]any{"target": cardTarget(c.InstanceID)}))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withTurn(9, 0, "precombat_main"), withBattlefield(bf...),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(), Source: src.InstanceID,
			Reason:     "target nonland permanent",
			PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: ids, Players: players},
		}))
	return input(0, v, moves...)
}

func fiveManaCommander() protocol.CardView {
	c := creature(cardID(40), 1, "Boss", 3, 4, commander())
	c.ManaCost = "{3}{B}{G}"
	return c
}

func TestATriggerTakesTheCommanderOverALesserCreature(t *testing.T) {
	in := exilePrompt(t, nil, fiveManaCommander(), creature(cardID(31), 1, "Bear", 2, 3))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Boss" {
		t.Errorf("chose %q, want the commander", got)
	}
	if got := chose(t, in, decide(t, commanderPickCap(), in)); got != "Bear" {
		t.Errorf("with the switch off it chose %q; the test no longer shows the difference", got)
	}
}

// The commander still comes back: a much bigger creature that does not is
// the pick.
func TestATriggerStillTakesTheBiggerThreatOverACommander(t *testing.T) {
	in := exilePrompt(t, nil, fiveManaCommander(), creature(cardID(31), 1, "Colossal Dreadmaw", 6, 6, keywords("trample")))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Colossal Dreadmaw" {
		t.Errorf("chose %q; the commander comes back and the 6/6 does not", got)
	}
}

// A prompt that offers players is damage of an amount its row does not
// declare: the cap stays.
func TestAnAnyTargetPromptKeepsTheCommanderCap(t *testing.T) {
	in := exilePrompt(t, []string{seatID(1).String()}, fiveManaCommander(), creature(cardID(31), 1, "Bear", 2, 3))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Bear" {
		t.Errorf("chose %q, want the capped price's pick", got)
	}
}

// A spell still being weighed keeps the cap: a card is spent on it.
func TestASpellKeepsTheCommanderCap(t *testing.T) {
	in := vindicateWindow(t, nil, nil, fiveManaCommander(), creature(cardID(31), 1, "Bear", 2, 3))
	on, off := decide(t, heuristic.New(), in), decide(t, commanderPickCap(), in)
	if on.Index != off.Index || on.Reason != off.Reason {
		t.Errorf("the cast moved from %q (%s) to %q (%s)", chose(t, in, off), off.Reason, chose(t, in, on), on.Reason)
	}
}
