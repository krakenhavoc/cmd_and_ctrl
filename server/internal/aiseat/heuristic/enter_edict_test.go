package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_edict_test.go is #7653's Config.PriceEnterEdicts
// (judged-57eab042-1753-s1, Merciless Executioner).

// edictCast prices the cast of a 3/1 whose triggered row is label, over
// the given board, with the switch on and off.
func edictCast(t *testing.T, label string, edit func(*protocol.AbilityRowView), board ...protocol.CardView) (on, off float64) {
	t.Helper()
	row := protocol.AbilityRowView{Kind: "triggered", Label: label,
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}}
	if edit != nil {
		edit(&row)
	}
	orc := creature(cardID(1), 0, "Orc", 3, 1, func(c *protocol.CardView) {
		c.ManaCost = "{2}{B}"
		c.AbilityRows = []protocol.AbilityRowView{row}
	})
	v := newView([]protocol.PlayerView{newSeat(0, withHand(orc)), newSeat(1), newSeat(2)},
		withBattlefield(append(forests(4, 20), board...)...), withTurn(9, 0, "precombat_main"))
	m := castMove(t, 0, cardID(1), "Cast Orc")
	c := heuristic.DefaultConfig()
	on = valueOf(t, heuristic.New(), v, 1, passMove(0), m)
	c.PriceEnterEdicts = false
	return on, valueOf(t, heuristic.NewWithConfig(c), v, 1, passMove(0), m)
}

func TestEnterEdictTakesTheOpponentsOnlyCreatures(t *testing.T) {
	token := func(c *protocol.CardView) { c.IsToken = true }
	big := creature(cardID(2), 1, "Big", 5, 5)
	other := creature(cardID(3), 2, "Other", 3, 3)
	mine := creature(cardID(4), 0, "Human", 1, 1, token)
	const each = "Each player sacrifices a creature"

	on, off := edictCast(t, each, nil, big, other, mine)
	if on < off+7 {
		t.Errorf("an edict on a lone 5/5 and a lone 3/3 adds %.2f, want most of both bodies", on-off)
	}
	if fodder, _ := edictCast(t, each, nil, big, other, mine, creature(cardID(5), 1, "Bird", 1, 1, token)); fodder >= on {
		t.Errorf("with a 1/1 to give up in the 5/5's place it scored %.2f, want less than %.2f", fodder, on)
	}
	if on, off := edictCast(t, each, nil, mine); on >= off {
		t.Errorf("with only the bot's creature to lose it scored %.2f against %.2f, want less", on, off)
	}
	if on, off := edictCast(t, "Each opponent sacrifices a nontoken creature", nil, creature(cardID(2), 1, "Bird", 1, 1, token)); on != off {
		t.Errorf("a nontoken edict on a lone token scored %.2f against %.2f, want no change", on, off)
	}
}

func TestEnterEdictLeavesOtherRowsAlone(t *testing.T) {
	big := creature(cardID(2), 1, "Big", 5, 5)
	for name, tc := range map[string]struct {
		label string
		edit  func(*protocol.AbilityRowView)
	}{
		"its own death":      {"Each player sacrifices a creature", func(r *protocol.AbilityRowView) { r.Dies = true }},
		"a death payoff":     {"Each opponent sacrifices a creature", func(r *protocol.AbilityRowView) { r.Purpose.DeathPayoff = true }},
		"a declared firing":  {"Each opponent sacrifices a creature", func(r *protocol.AbilityRowView) { r.Purpose.Fires = "your_upkeep" }},
		"a narrower victim":  {"Each opponent sacrifices a creature that dealt combat damage to you this turn", nil},
		"another effect too": {"Each opponent sacrifices a creature, return up to one creature card to your hand", nil},
	} {
		if on, off := edictCast(t, tc.label, tc.edit, big); on != off {
			t.Errorf("%s: scored %.2f with the switch and %.2f without, want no change", name, on, off)
		}
	}
}
