package botarena_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entwine_paid_proxy_test.go — bot281's Config.ModeProxyByManaPaid on a
// real engine: Promise of Power (entwine {4}, CR 702.42) with nine
// Swamps. Its bullets declare nothing, so each alone and both entwined
// kept the same proxy of the printed {2}{B}{B}{B}, and the tie went to
// the enumerator's first: "draw five" alone, four Swamps left idle.

const oraclePromiseOfPower = "fde459b2-f45f-40d2-b328-58f65440f494"

func promiseTable(t *testing.T, swamps int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 20; j++ {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 40 && g.Turn.Step != game.StepPrecombatMain; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards, me.Command.Cards = nil, nil
	mk := func(name, typ, cost, oracle string) game.Card {
		c := game.Card{Name: name, TypeLine: typ, ManaCost: cost, OracleID: oracle, InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		return c
	}
	promise := mk("Promise of Power", "Sorcery", "{2}{B}{B}{B}", oraclePromiseOfPower)
	me.Hand.PushTop(promise)
	for i := 0; i < swamps; i++ {
		g.Battlefield.PushTop(mk("Swamp", "Basic Land — Swamp", "", ""))
	}
	return g, me, promise.InstanceID
}

func promiseDecide(t *testing.T, g *game.Game, me *game.Player, cfg heuristic.Config) (offers []legal.Move, pick legal.Move) {
	t.Helper()
	pol := heuristic.NewWithConfig(cfg)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	d, err := pol.Decide(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves, in.Moves[d.Index]
}

func entwined(t *testing.T, m legal.Move) bool {
	t.Helper()
	return len(decodeModes(t, m)) == 2
}

func decodeModes(t *testing.T, m legal.Move) []int {
	t.Helper()
	var p struct {
		Modes []int `json:"modes"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	return p.Modes
}

// TestPromiseOfPowerEntwinesWithTheManaUp: with nine Swamps the bot
// casts Promise of Power entwined; with the switch off it casts one
// bullet; with five Swamps, where entwine isn't offered, it still casts it.
func TestPromiseOfPowerEntwinesWithTheManaUp(t *testing.T) {
	g, me, card := promiseTable(t, 9)
	off := heuristic.DefaultConfig()
	off.ModeProxyByManaPaid = false
	moves, pick := promiseDecide(t, g, me, off)
	var offered bool
	for _, m := range moves {
		if m.Source == card && entwined(t, m) {
			offered = true
		}
	}
	if !offered {
		t.Fatal("the entwined cast is not offered with nine Swamps")
	}
	if pick.Source == card && entwined(t, pick) {
		t.Errorf("with ModeProxyByManaPaid off the bot chose %q; the test no longer shows bot281", pick.Label)
	}
	_, pick = promiseDecide(t, g, me, heuristic.DefaultConfig())
	if pick.Source != card || !entwined(t, pick) {
		t.Errorf("with nine Swamps the bot chose %q, want Promise of Power entwined", pick.Label)
	}

	g, me, card = promiseTable(t, 5)
	_, pick = promiseDecide(t, g, me, heuristic.DefaultConfig())
	if pick.Source != card {
		t.Errorf("with five Swamps the bot chose %q, want Promise of Power", pick.Label)
	}
	if heuristic.BaselineConfig().ModeProxyByManaPaid {
		t.Error("BaselineConfig must price as before")
	}
}
