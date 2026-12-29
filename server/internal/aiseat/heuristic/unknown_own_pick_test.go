package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unknown_own_pick_test.go is #9989's Config.UnknownOwnPickZero: a pick of
// the bot's own or its teammate's permanent by a spell that declares no
// purpose and no Harmful or Beneficial clause.

func unknownOwnPick(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.UnknownOwnPickZero = on
	return heuristic.NewWithConfig(c)
}

// unknownPickTable is a 2HG table where the bot holds Pest Infestation's
// shape with no purpose declared ("Destroy up to X target artifacts and/or
// enchantments", an instant here), and only its own team's artifacts are
// on the battlefield: its Fellwar Stone and the teammate's Lightning
// Greaves.
func unknownPickTable(t *testing.T) aiseat.Input {
	t.Helper()
	stone := artifact(cardID(1), 0, "Fellwar Stone")
	greaves := artifact(cardID(2), 1, "Lightning Greaves")
	greaves.ManaAbilities = nil
	mine := cardID(20)
	seats := teamSeats(30, 30)
	seats[0].Hand.Cards = []protocol.CardView{spell(mine, 0, "Pest Infestation", "{2}{G}")}
	v := newView(seats,
		withBattlefield(append([]protocol.CardView{stone, greaves}, manaLands(4, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, mine, "Destroy the Greaves", cardTarget(greaves.InstanceID)),
		castMove(t, 0, mine, "Destroy the Greaves and the Stone", cardTarget(greaves.InstanceID), cardTarget(stone.InstanceID)))
}

func TestAnUnknownSpellGainsNothingForItsTeamsPicks(t *testing.T) {
	in := unknownPickTable(t)
	if off := rankValue(t, unknownOwnPick(false), in, "Destroy the Greaves"); off <= 0 {
		t.Fatalf("switch off: the teammate's Greaves priced %+.2f; the test no longer shows the problem", off)
	}
	for _, label := range []string{"Destroy the Greaves", "Destroy the Greaves and the Stone"} {
		if v := rankValue(t, unknownOwnPick(true), in, label); v > 0 {
			t.Errorf("%s priced %+.2f, want no more than passing", label, v)
		}
	}
	if got := chose(t, in, decide(t, unknownOwnPick(true), in)); got != "Pass priority" {
		t.Errorf("chose %q, want to pass", got)
	}
}

// A pick of an opponent's permanent keeps its price, and so does a pick
// whose clause the card declares Beneficial.
func TestAnUnknownSpellKeepsItsOtherPicks(t *testing.T) {
	stone := artifact(cardID(1), 0, "Fellwar Stone")
	vault := artifact(cardID(3), 2, "Mind Stone")
	mine := cardID(20)
	seats := teamSeats(30, 30)
	seats[0].Hand.Cards = []protocol.CardView{spell(mine, 0, "Pest Infestation", "{2}{G}")}
	v := newView(seats,
		withBattlefield(append([]protocol.CardView{stone, vault}, manaLands(4, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Destroy the Mind Stone", cardTarget(vault.InstanceID)),
		castMove(t, 0, mine, "Destroy the Mind Stone and the Stone", cardTarget(vault.InstanceID), cardTarget(stone.InstanceID)))
	if on, off := rankValue(t, unknownOwnPick(true), in, "Destroy the Mind Stone"), rankValue(t, unknownOwnPick(false), in, "Destroy the Mind Stone"); on != off {
		t.Errorf("the opponent's Mind Stone priced %+.2f, want %+.2f as before", on, off)
	}
	both := "Destroy the Mind Stone and the Stone"
	if on, off := rankValue(t, unknownOwnPick(true), in, both), rankValue(t, unknownOwnPick(false), in, both); on >= off {
		t.Errorf("the pick of its own Fellwar Stone beside it priced %+.2f, want below %+.2f", on, off)
	}

	seats[0].Hand.Cards[0].LegalTargets = &protocol.LegalTargetsView{Beneficial: true, Cards: []string{stone.InstanceID, vault.InstanceID}, Max: 2}
	in = input(0, newView(seats,
		withBattlefield(append([]protocol.CardView{stone, vault}, manaLands(4, 0, 100)...)...),
		withTurn(7, 0, "precombat_main")), passMove(0),
		castMove(t, 0, mine, "Help the Stone", cardTarget(stone.InstanceID)))
	if on, off := rankValue(t, unknownOwnPick(true), in, "Help the Stone"), rankValue(t, unknownOwnPick(false), in, "Help the Stone"); on != off {
		t.Errorf("a Beneficial clause at its own Stone priced %+.2f, want %+.2f as before", on, off)
	}
}
