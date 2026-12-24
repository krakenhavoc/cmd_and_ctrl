package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6696: the real catalog, view and enumerator. The bot holds Swords to
// Plowshares facing Dragonlord Dromoka and a 9/9 flyer. At 12 life Dromoka's
// controller kills it next turn, when it can't cast, and Swords on the 9/9
// is the way out; at 40 it waits.
func TestHeuristicSwordsBeforeDromokasTurn(t *testing.T) {
	for _, tc := range []struct {
		name    string
		life    int
		enabled bool
		want    legal.Kind
	}{
		{"lethal", 12, true, legal.KindCast},
		{"lethal, back-out", 12, false, legal.KindPass},
		{"healthy", 40, true, legal.KindPass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 6696)
			advanceToStep(t, g, game.StepPrecombatMain)
			me := g.Seats[g.Turn.ActiveSeat]
			them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			giant, swords := uuid.New(), uuid.New()
			known := map[uuid.UUID]bool{me.ID: true, them.ID: true}
			g.WithWriteLock(func() {
				for _, s := range g.Seats {
					s.Hand.Cards = nil
					s.Command.Cards = nil
				}
				me.Life = tc.life
				g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Dragonlord Dromoka",
					OracleID: "82cdd612-3322-4372-810f-1ff106ea8e6a", TypeLine: "Legendary Creature — Elder Dragon", ManaCost: "{4}{G}{W}",
					Power: 5, Toughness: 7, Owner: them.ID, Controller: them.ID, KnownBy: known})
				g.Battlefield.PushTop(game.Card{InstanceID: giant, Name: "Test Dragon", TypeLine: "Creature — Dragon", ManaCost: "{6}{R}{R}",
					Power: 9, Toughness: 9, Owner: them.ID, Controller: them.ID, KnownBy: known})
				g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Plains", TypeLine: "Basic Land — Plains",
					Owner: me.ID, Controller: me.ID, KnownBy: known})
				me.Hand.Cards = []game.Card{{InstanceID: swords, Name: "Swords to Plowshares",
					OracleID: "b1544f21-7e98-461b-aed5-e748b0168c52", TypeLine: "Instant", ManaCost: "{W}",
					Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}}
			})
			g.BumpLayerVersionForTest()
			moves := legal.EnumerateFor(g, me.ID)
			in := aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves}
			cfg := heuristic.DefaultConfig()
			cfg.ActBeforeLockedTurn = tc.enabled
			d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			m := moves[d.Index]
			if m.Kind != tc.want {
				t.Fatalf("chose %q (%s), want a %s", m.Label, d.Reason, tc.want)
			}
			if m.Kind == legal.KindCast {
				if ids := targetIDs(t, m); m.Source != swords || len(ids) != 1 || ids[0] != giant {
					t.Errorf("chose %q, want Swords at the 9/9", m.Label)
				}
			}
		})
	}
}
