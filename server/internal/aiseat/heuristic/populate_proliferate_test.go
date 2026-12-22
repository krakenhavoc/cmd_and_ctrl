package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// populate_proliferate_test.go pins #7041's
// Config.PricePopulateProliferate (populate_proliferate.go): Cayth,
// Famed Mechanist's "{2}, {T}: Choose one — populate; or proliferate" is
// priced by its better bullet, and the mode_pick that follows takes it.

// cayth is a seat-0 Cayth whose modal row carries its bullets' riders as
// the view stamps them.
func cayth(id string) protocol.CardView {
	c := creature(id, 0, "Cayth, Famed Mechanist", 3, 3)
	c.TypeLine = "Legendary Creature — Dwarf Artificer"
	c.ManaCost = "{1}{U}{R}{W}"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{2}, {T}: Choose one — populate; or proliferate.", ManaCost: "{2}", TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}},
		Modes: &protocol.ModeSpecView{Min: 1, Max: 1, Options: []protocol.ModeOptionView{
			{Label: "Populate.", Purpose: &protocol.PurposeView{Populate: 1}},
			{Label: "Proliferate.", Purpose: &protocol.PurposeView{Proliferate: 1}},
		}},
	}}
	return c
}

func caythMove(t *testing.T, src string) legal.Move {
	return activateMove(t, 0, src, "Cayth, Famed Mechanist: {2}, {T}: Choose one — populate; or proliferate.", &legal.MoveCost{Mana: "{2}"})
}

func noPopulate() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PricePopulateProliferate = false
	return heuristic.NewWithConfig(cfg)
}

func caythValues(t *testing.T, board ...protocol.CardView) (on, off float64, d string) {
	t.Helper()
	src := cardID(1)
	board = append(append(manaLands(2, 0, 90), cayth(src)), board...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0), caythMove(t, src)}
	in := input(0, v, moves...)
	on = rankValue(t, heuristic.New(), in, moves[1].Label)
	off = rankValue(t, noPopulate(), in, moves[1].Label)
	return on, off, chose(t, in, decide(t, heuristic.New(), in))
}

// TestCaythPopulatesTheBestToken: a 4/4 Angel token on the bot's side.
// The populate is worth a second Angel, well over the flat price.
func TestCaythPopulatesTheBestToken(t *testing.T) {
	angel := creature(cardID(5), 0, "Angel", 4, 4, keywords("flying"))
	angel.IsToken = true
	angel.TypeLine = "Token Creature — Angel"
	on, off, d := caythValues(t, angel)
	if on <= off+1 {
		t.Errorf("Cayth's row priced %.2f on, %.2f off; want the Angel copy well over the flat price", on, off)
	}
	if d != "Cayth, Famed Mechanist: {2}, {T}: Choose one — populate; or proliferate." {
		t.Errorf("chose %q, want Cayth's row", d)
	}
}

// TestCaythProliferatesCounters: no token, but two creatures with +1/+1
// counters and a planeswalker. The proliferate bullet prices the row.
func TestCaythProliferatesCounters(t *testing.T) {
	a := creature(cardID(5), 0, "Servo Host", 3, 3)
	a.Counters = map[string]int{"+1/+1": 2}
	b := creature(cardID(6), 0, "Hulk", 4, 4)
	b.Counters = map[string]int{"+1/+1": 1}
	on, off, _ := caythValues(t, a, b)
	if on <= off+0.3 {
		t.Errorf("Cayth's row priced %.2f on, %.2f off; want the proliferate over the flat price", on, off)
	}
}

// TestCaythWithNothingToCopyKeepsTheFlatPrice: no token and no counter.
// Neither bullet does anything, so the row keeps the price it had.
func TestCaythWithNothingToCopyKeepsTheFlatPrice(t *testing.T) {
	on, off, _ := caythValues(t, creature(cardID(5), 0, "Bear", 2, 2))
	if on != off {
		t.Errorf("Cayth's row priced %.2f on, %.2f off; with nothing to copy or grow it keeps the flat price", on, off)
	}
}

// TestCaythModePickTakesProliferateWithNoToken: the mode_pick that
// follows the activation takes the bullet that does something.
func TestCaythModePickTakesProliferateWithNoToken(t *testing.T) {
	a := creature(cardID(5), 0, "Servo Host", 3, 3)
	a.Counters = map[string]int{"+1/+1": 2}
	in := modePickInput(t, 1, 1, []bullet{
		{0, untargeted("Populate.", &protocol.PurposeView{Populate: 1})},
		{1, untargeted("Proliferate.", &protocol.PurposeView{Proliferate: 1})},
	}, withBattlefield(a))
	if got := pickWith(t, heuristic.New(), in); got != "Proliferate." {
		t.Errorf("picked %q, want Proliferate.", got)
	}
}
