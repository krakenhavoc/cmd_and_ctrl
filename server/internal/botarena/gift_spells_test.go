package botarena_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9675 on a real engine: a spell that puts counters on "target creature"
// goes on the bot's own creature. Each of these went on the opponent's
// largest, priced as removing it.
func TestACounterSpellIsNotCastOnAnOpponentsCreature(t *testing.T) {
	for _, tc := range []struct{ name, types, cost string }{
		{"Expanded Anatomy", "Sorcery — Lesson", "{3}"},
		{"Travel Preparations", "Sorcery", "{1}{G}"},    // two targets
		{"Honor", "Sorcery", "{W}"},                     // draws a card too
		{"Unbounded Potential", "Instant", "{1}{W}"},    // a mode
		{"Render Speechless", "Sorcery", "{2}{W}{B}"},   // the second clause
		{"Shoulder to Shoulder", "Sorcery", "{2}{W}"},   // support
		{"Blessings of Nature", "Sorcery", "{4}{G}"},    // divided counters
		{"Where We're Going...", "Instant", "{1}{U}"},   // a keyword counter
		{"Increasing Savagery", "Sorcery", "{2}{G}{G}"}, // five counters
		{"Jund Charm", "Instant", "{B}{R}{G}"},          // a counter bullet
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := newRootcastTable(t, 2)
			tb.me.Hand.Cards = nil
			put := func(z *game.Zone, c game.Card) uuid.UUID {
				c.InstanceID, c.Owner, c.Controller = uuid.New(), tb.me.ID, tb.me.ID
				c.KnownBy = map[uuid.UUID]bool{}
				for _, s := range tb.g.Seats {
					c.KnownBy[s.ID] = true
				}
				z.PushTop(c)
				return c.InstanceID
			}
			for _, land := range []string{"Island", "Swamp", "Plains", "Forest", "Mountain"} {
				put(tb.g.Battlefield, game.Card{Name: land, TypeLine: "Basic Land — " + land})
				put(tb.g.Battlefield, game.Card{Name: land, TypeLine: "Basic Land — " + land})
			}
			src := put(tb.me.Hand, game.Card{Name: tc.name, TypeLine: tc.types, ManaCost: tc.cost, OracleID: oracleOf(t, tc.name)})

			for tb.g.Turn.Step != game.StepPrecombatMain {
				if _, err := tb.g.AdvanceStep(); err != nil {
					t.Fatal(err)
				}
			}
			decide := func(cfg heuristic.Config) legal.Move {
				pol := heuristic.NewWithConfig(cfg)
				in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
				in.Moves = legal.EnumerateForWithOptions(tb.g, tb.me.ID, legal.Options{OrderTargets: pol.TargetOrder(in)})
				d, err := pol.Decide(t.Context(), in)
				if err != nil {
					t.Fatal(err)
				}
				return in.Moves[d.Index]
			}
			if m := decide(heuristic.DefaultConfig()); m.Source != src || aimsAtTheirs(tb, m) {
				t.Errorf("the bot chose %q, want the spell on its own creature", m.Label)
			}
		})
	}
}
