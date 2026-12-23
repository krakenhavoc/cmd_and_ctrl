package botarena_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// walker_draw_purpose_test.go — #6665: a loyalty ability that draws a
// fixed number of cards declares the draw, and the declaration reaches the
// heuristic from the live catalog. Without one the ability is worth the
// flat activation price less its loyalty, so The Aetherspark's −5 sat at
// −1.50, below passing, whatever its loyalty.

// walkerWindow is the active seat's precombat main phase on a real engine
// with the planeswalker alone on its board, its catalog rows live, and an
// empty hand.
func walkerWindow(t *testing.T, name, typeLine, manaCost, oracleID string, loyalty int) aiseat.Input {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := 0; j < 40; j++ {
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
	me.Hand.Cards = nil
	c := game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: manaCost, OracleID: oracleID,
		Owner: me.ID, Controller: me.ID,
		Counters: map[string]int{"loyalty": loyalty}, KnownBy: map[uuid.UUID]bool{},
	}
	for _, s := range g.Seats {
		c.KnownBy[s.ID] = true
	}
	g.Battlefield.PushTop(c)
	return aiseat.Input{
		View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID,
		Moves: legal.EnumerateFor(g, me.ID),
	}
}

// stripRowPurposes is in with every activated row's purpose removed: the
// view a catalog that declares nothing would send.
func stripRowPurposes(in aiseat.Input) aiseat.Input {
	cards := append([]protocol.CardView(nil), in.View.Battlefield.Cards...)
	for i := range cards {
		rows := append([]protocol.ActivatedAbilityView(nil), cards[i].ActivatedAbilities...)
		for j := range rows {
			rows[j].Purpose = nil
		}
		cards[i].ActivatedAbilities = rows
	}
	in.View.Battlefield.Cards = cards
	return in
}

func pickedLabel(t *testing.T, in aiseat.Input) string {
	t.Helper()
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

// The −5 is worth more than passing. The window offers only those two: the
// +1 still outbids the −5 whenever both are on offer (0.90 or more against
// 0.40), because each loyalty counter is priced the same at 31 as at 6, so
// the strength position judged-cb835e6b-1380-s3 stays a known miss.
func TestAethersparkDrawBeatsPassing(t *testing.T) {
	in := walkerWindow(t, "The Aetherspark", "Legendary Artifact Planeswalker — Equipment", "{4}", "483c747a-b602-4747-95bc-72c2c17ed509", 31)
	const draw = "The Aetherspark: −5: Draw two cards."
	var moves []legal.Move
	for _, m := range in.Moves {
		if m.Kind == legal.KindPass || m.Label == draw {
			moves = append(moves, m)
		}
	}
	if len(moves) != 2 {
		t.Fatalf("the engine offers %d of the pass and the −5; want both", len(moves))
	}
	in.Moves = moves
	if got := pickedLabel(t, stripRowPurposes(in)); got == draw {
		t.Fatal("with nothing declared the heuristic still draws: the test shows nothing")
	}
	if got := pickedLabel(t, in); got != draw {
		t.Errorf("the heuristic chose %q; want the −5", got)
	}
}

// With every move on offer, Ugin on 12 loyalty takes the −10 that draws
// seven cards.
func TestUginDrawsSeven(t *testing.T) {
	in := walkerWindow(t, "Ugin, the Spirit Dragon", "Legendary Planeswalker — Ugin", "{8}", "eecb3047-a563-441a-9175-200421981ac3", 12)
	const ultimate = "Ugin, the Spirit Dragon: −10:"
	if got := pickedLabel(t, stripRowPurposes(in)); strings.HasPrefix(got, ultimate) {
		t.Fatal("with nothing declared the heuristic still takes the −10: the test shows nothing")
	}
	if got := pickedLabel(t, in); !strings.HasPrefix(got, ultimate) {
		t.Errorf("the heuristic chose %q; want the −10", got)
	}
}
