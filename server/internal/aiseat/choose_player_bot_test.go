package aiseat_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

var testChoosePlayerBotThen = game.RegisterOptionPickThen("test/3615-choose-player-bot",
	func(*game.Game, game.OptionPicked) error { return nil })

// #3615: a "choose an opponent" queued by the engine, enumerated by
// legal and read through the seat's view. A harm (Myrkul's Edict) goes
// to the opponent leading with three Dragons, a benefit (Wishclaw
// Talisman) to the opponent with nothing; with Config.PricePlayerChoices
// off both go to the first seat offered, as before.
func TestHeuristicChoosesAPlayerByWhatTheCardDoesToThem(t *testing.T) {
	for _, tc := range []struct {
		purpose game.ControlPurpose
		want    int // index into the opponents in turn order
	}{{game.ControlForHarm, 1}, {game.ControlForBenefit, 2}} {
		g := newSettledFourSeatTable(t, 3615)
		advanceToStep(t, g, game.StepPrecombatMain)
		me := g.Seats[g.Turn.ActiveSeat]
		var opps []*game.Player
		for i := 1; i < len(g.Seats); i++ {
			opps = append(opps, g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)])
		}
		g.WithWriteLock(func() {
			g.Battlefield.Cards = nil
			for i := 0; i < 3; i++ {
				g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Shivan Dragon", TypeLine: "Creature — Dragon",
					ManaCost: "{4}{R}{R}", Power: 5, Toughness: 5, Owner: opps[1].ID, Controller: opps[1].ID})
			}
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear",
				ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: opps[0].ID, Controller: opps[0].ID})
			g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
				Chooser:  me.ID,
				Among:    []uuid.UUID{opps[0].ID, opps[1].ID, opps[2].ID},
				Question: "choose an opponent",
				Purpose:  tc.purpose,
				ThenKey:  testChoosePlayerBotThen,
			})
		})
		moves := legal.EnumerateFor(g, me.ID)
		in := aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves}
		seatOf := func(m legal.Move) string {
			var p struct {
				OptionIndex *int `json:"option_index"`
			}
			if err := json.Unmarshal(m.Params, &p); err != nil || p.OptionIndex == nil {
				return ""
			}
			return in.View.PendingChoices[0].PickOptions[*p.OptionIndex].Player
		}
		first := seatOf(moves[0])
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			cfg.PricePlayerChoices = on
			d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			want := opps[tc.want].ID.String()
			if !on {
				want = first
			}
			if got := seatOf(moves[d.Index]); got != want {
				t.Errorf("%s, PricePlayerChoices=%v: chose %q (%s), want seat %s", tc.purpose, on, got, moves[d.Index].Label, want)
			}
		}
		if first == opps[tc.want].ID.String() {
			t.Errorf("%s: the seat wanted is offered first, so the test proves nothing", tc.purpose)
		}
	}
}
