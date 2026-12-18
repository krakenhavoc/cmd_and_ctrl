package aiseat_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// xlife_offer_game_test.go is #6711's end-to-end check, #1060's shape:
// a lobby-built heuristic seat holding Toxic Deluge is offered the cast
// at each creature toughness on the board, because its XOffer reached
// legal.Options.OfferX. The same board enumerated as every non-bot
// caller does offers the one largest X.

const oracleToxicDelugeBot = "afaef788-34d1-460b-b884-9d7ae6ddeb18"

func TestALobbySeatIsOfferedTheDelugeAtTheBoardsToughness(t *testing.T) {
	room := newGraveyardRoom(t, 10601)
	g := room.Game
	bot, opp := g.Seats[0], g.Seats[1]
	bot.Life = 34

	deluge := seedHand(g, bot, game.Card{Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}", OracleID: oracleToxicDelugeBot})
	for i := 0; i < 3; i++ {
		seedBattlefield(g, bot, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	}
	seedBattlefield(g, opp, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 3, ManaCost: "{1}{W}"})

	inner, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	watch := &orderWatcher{
		inner: inner, g: g, seat: bot.ID,
		want: func(moves []legal.Move) bool { return len(delugeXs(moves, deluge)) > 0 },
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := startBot(t, ctx, room, bot.ID, watch, aiseat.Config{MaxThink: 2 * time.Second}, nil, testLogger())
	h := startBot(t, ctx, room, opp.ID, passPolicy{}, aiseat.Config{}, nil, testLogger())

	waitFor(t, "a window offering Toxic Deluge", func() bool {
		_, _, ok := watch.snapshot()
		return ok
	})
	cancel()
	waitForRunner(t, "the bot to stop", r)
	waitForRunner(t, "the opponent to stop", h)

	offered, baseline, _ := watch.snapshot()
	got := delugeXs(offered, deluge)
	if !got[3] {
		t.Errorf("a lobby seat was offered the Deluge at X %v; with a toughness-3 Wall on the board "+
			"its XOffer should have added X=3 (#6711)", got)
	}
	if base := delugeXs(baseline, deluge); len(base) != 1 || base[3] {
		t.Fatalf("the fixture is broken: the unhooked enumeration offered X %v, want the one largest X", base)
	}
}

// delugeXs is the set of X values the moves cast src at.
func delugeXs(moves []legal.Move, src uuid.UUID) map[int]bool {
	out := map[int]bool{}
	for _, m := range moves {
		if m.Kind != legal.KindCast || m.Source != src {
			continue
		}
		var p struct {
			X int `json:"x_value"`
		}
		if json.Unmarshal(m.Params, &p) == nil {
			out[p.X] = true
		}
	}
	return out
}
