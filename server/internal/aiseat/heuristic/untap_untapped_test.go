package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_untapped_test.go is Config.SelfUntapReadsTapped
// (untap_untapped.go, #7772). data63's seed 7950101, round 16: the bot
// paid Staff of Compleation's "{5}: Untap this artifact." seven times
// in one main phase at an untapped Staff. Sage of the Maze tapped a land
// to untap an untapped Sage four times in the same 64 games.

const staffUntap = "Staff of Compleation: {5}: Untap this artifact."

// staff is Staff of Compleation as the wire sends it, with its mana
// ability, its draw row and its declared self-untap.
func staffOfCompleation(tapped bool) protocol.CardView {
	c := rock(cardID(1), 0, "Staff of Compleation", "{3}",
		protocol.ManaAbilityView{TapCost: true, Produced: "{W|U|B|R|G}"})
	c.Tapped = tapped
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, Ref: "own:0", Label: "{T}, Pay 4 life: Draw a card.", TapCost: true, LifeCost: 4,
			Purpose: &protocol.PurposeView{Draws: 1}},
		{Index: 1, Ref: "own:1", Label: "{5}: Untap this artifact.", ManaCost: "{5}", UntapSelf: true},
	}
	return c
}

func staffUntapTable(t *testing.T, tapped bool) aiseat.Input {
	t.Helper()
	board := []protocol.CardView{staffOfCompleation(tapped)}
	for i := 0; i < 6; i++ {
		board = append(board, land(cardID(10+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(board...), withTurn(16, 0, "postcombat_main"))
	m := untapMove(t, 0, cardID(1), staffUntap)
	m.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 1})
	return input(0, v, passMove(0), m)
}

// Before #7772 the row declared nothing, and was taken as a mana sink.
func TestTheBotDoesNotUntapAnUntappedStaff(t *testing.T) {
	in := staffUntapTable(t, false)
	undeclared := staffUntapTable(t, false)
	undeclared.View.Battlefield.Cards[0].ActivatedAbilities[1].UntapSelf = false
	if got := chose(t, undeclared, decide(t, heuristic.New(), undeclared)); got != staffUntap {
		t.Fatalf("with the row undeclared the bot chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: the Staff is untapped, so its untap does nothing", got)
	}
}

// A tapped Sage still nets two mana from its untap: #2500's rule keeps
// it.
func TestTheBotStillUntapsATappedSage(t *testing.T) {
	in, label := sageTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("the bot chose %q over untapping a tapped Sage for two mana", got)
	}
}

func sageTable(t *testing.T, tapped bool) (aiseat.Input, string) {
	t.Helper()
	sage := creature(cardID(1), 0, "Sage of the Maze", 1, 3)
	sage.Tapped = tapped
	sage.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{W|U|B|R|G}{W|U|B|R|G}"}}
	sage.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, Ref: "own:0", Label: "Tap an untapped Gate you control: Untap this creature.", UntapSelf: true},
	}
	gate := land(cardID(10), 0)
	gate.TypeLine = "Land — Gate"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(sage, gate), withTurn(19, 1, "end"))
	label := "Sage of the Maze: Tap an untapped Gate you control: Untap this creature."
	return input(0, v, passMove(0), untapMove(t, 0, cardID(1), label)), label
}

// Sage of the Maze declares its untap and makes two mana, so #2500's
// rule let it tap a Gate to untap a Sage that was not tapped, in the
// end step before its own turn (seed 7950101, round 19).
func TestTheBotDoesNotUntapAnUntappedSage(t *testing.T) {
	in, label := sageTable(t, false)
	off := heuristic.DefaultConfig()
	off.SelfUntapReadsTapped = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != label {
		t.Fatalf("with the switch off the bot chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q: the Sage is untapped, so its untap only taps a Gate", got)
	}
}
