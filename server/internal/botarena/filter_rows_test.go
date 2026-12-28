package botarena_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9555 on a real engine: four Forests and an Island idle, one artifact in hand. One
// that makes the bot no extra mana was never cast, whatever else it does.
func TestAnArtifactThatMakesNoExtraManaIsCastForItsOtherAbilities(t *testing.T) {
	for _, tc := range []struct {
		name, cost string
		on, off    bool // cast with Config.FilterRowsPriced on, and off
	}{
		{"Prophetic Prism", "{2}", true, false},           // draws a card; filters mana
		{"Barrels of Blasting Jelly", "{1}", true, false}, // 5 damage; filters mana
		{"Mimic", "{2}", true, false},                     // a 3/3 body; one mana, once
		{"Dragonbroods' Relic", "{1}{G}", true, false},    // a 4/4 Dragon; taps a creature for its mana
		{"Springleaf Drum", "{1}", false, false},          // nothing but mana the bot never taps for
		{"Moonsnare Prototype", "{U}", false, false},      // its other ability is the hand's
		{"Mind Stone", "{2}", true, true},                 // a real rock keeps its own rule
	} {
		for _, on := range []bool{true, false} {
			tb := newRootcastTable(t, 2)
			tb.me.Hand.Cards = nil
			put := func(z *game.Zone, c game.Card) {
				c.InstanceID, c.Owner, c.Controller = uuid.New(), tb.me.ID, tb.me.ID
				c.KnownBy = map[uuid.UUID]bool{tb.me.ID: true}
				z.PushTop(c)
			}
			put(tb.g.Battlefield, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
			put(tb.me.Hand, game.Card{Name: tc.name, TypeLine: "Artifact", ManaCost: tc.cost, OracleID: oracleOf(t, tc.name)})
			for tb.g.Turn.Step != game.StepPostcombatMain {
				if _, err := tb.g.AdvanceStep(); err != nil {
					t.Fatal(err)
				}
			}

			cfg := heuristic.DefaultConfig()
			cfg.FilterRowsPriced = on
			pol := heuristic.NewWithConfig(cfg)
			in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
			in.Moves = legal.EnumerateFor(tb.g, tb.me.ID)
			offered := false
			for _, m := range in.Moves {
				offered = offered || m.Label == "Cast "+tc.name
			}
			if !offered {
				t.Fatalf("%s is not on offer", tc.name)
			}
			d, err := pol.Decide(t.Context(), in)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.off
			if on {
				want = tc.on
			}
			if got := strings.HasPrefix(in.Moves[d.Index].Label, "Cast "); got != want {
				t.Errorf("%s with FilterRowsPriced %v: chose %q (%s), want a cast: %v", tc.name, on, in.Moves[d.Index].Label, d.Reason, want)
			}
		}
	}
}
