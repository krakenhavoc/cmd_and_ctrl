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

// #3615: the real enumerator offers Wear Down's promised cast once per
// opponent (legal/cast.go's giftRecipients). With two artifacts to
// destroy, the heuristic promises the gift, and gives its card to the
// opponent with no board, not to the first seat listed, which leads
// with three Dragons. With Config.PriceGifts off it gives it to the
// first seat listed, as before.
func TestHeuristicGivesWearDownsGiftToTheWeakestOpponent(t *testing.T) {
	g := newSettledFourSeatTable(t, 3615)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	var opps []*game.Player
	for i := 1; i < len(g.Seats); i++ {
		opps = append(opps, g.Seats[(g.Turn.ActiveSeat+i)%len(g.Seats)])
	}
	leader, middle, weakest := opps[0], opps[1], opps[2]
	g.WithWriteLock(func() {
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		g.Battlefield.Cards = nil
		put := func(c game.Card, p *game.Player) {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
			g.Battlefield.PushTop(c)
		}
		ring := game.Card{Name: "Sol Ring", OracleID: "6ad8011d-3471-4369-9d68-b264cc027487", TypeLine: "Artifact", ManaCost: "{1}"}
		dragon := game.Card{Name: "Shivan Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{R}{R}", Power: 5, Toughness: 5}
		for i := 0; i < 3; i++ {
			put(dragon, leader)
		}
		put(ring, leader)
		put(ring, middle)
		for i := 0; i < 3; i++ {
			put(game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}, me)
		}
		me.Hand.Cards = []game.Card{{InstanceID: uuid.New(), Name: "Wear Down",
			OracleID: "27905301-333e-4cdd-90cf-188159fcf8e9", TypeLine: "Sorcery", ManaCost: "{1}{G}",
			Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}}
	})
	g.BumpLayerVersionForTest()
	moves := legal.EnumerateFor(g, me.ID)
	gifted := map[string]bool{}
	for _, m := range moves {
		if to := giftOpponent(t, m); to != "" {
			gifted[to] = true
		}
	}
	if len(gifted) != 3 {
		t.Fatalf("want a promised cast for each of the 3 opponents, got %d", len(gifted))
	}
	in := aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves}
	for _, tc := range []struct {
		on   bool
		want *game.Player
	}{{true, weakest}, {false, leader}} {
		cfg := heuristic.DefaultConfig()
		cfg.PriceGifts = tc.on
		d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		m := moves[d.Index]
		if got := giftOpponent(t, m); got != tc.want.ID.String() {
			t.Errorf("PriceGifts=%v: chose %q (gift to %q), want the gift to %s", tc.on, m.Label, got, tc.want.Name)
		}
	}
}

func giftOpponent(t *testing.T, m legal.Move) string {
	t.Helper()
	if m.Kind != legal.KindCast {
		return ""
	}
	var p struct {
		GiftOpponent string `json:"gift_opponent"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	return p.GiftOpponent
}
