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
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// leaving_host_test.go — #7865 on a real engine: the seat's view and its
// legal moves, with Basilisk Collar on a creature that stays and the trigger
// Echoing Assault schedules waiting on the bigger one.
func TestNoEquipMoveOntoATokenAboutToBeSacrificed(t *testing.T) {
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
	for i := 0; i < 40 && g.Turn.Step != game.StepPostcombatMain; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.Cards, me.Command.Cards = nil, nil
	put := func(c game.Card) uuid.UUID {
		c.InstanceID, c.Owner, c.Controller, c.KnownBy = uuid.New(), me.ID, me.ID, map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	stays := put(game.Card{Name: "Scion of Calamity", TypeLine: "Creature — Elf Druid", Power: 5, Toughness: 4})
	token := put(game.Card{Name: "Rolling Hamsphere", TypeLine: "Creature — Hamster", Power: 8, Toughness: 8, Tapped: true})
	put(game.Card{
		Name: "Basilisk Collar", TypeLine: "Artifact — Equipment", ManaCost: "{1}",
		OracleID:   "f5f4dd28-f4ae-4d39-b9b8-6ebfd63c93fe",
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: stays},
	})
	for range 3 {
		put(game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	window := func() aiseat.Input {
		return aiseat.Input{
			View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID,
			Moves: legal.EnumerateFor(g, me.ID),
		}
	}
	moved := func(in aiseat.Input) bool {
		d, err := heuristic.New().Decide(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		m := in.Moves[d.Index]
		return m.Type == legal.TypeActivateAbility && strings.Contains(string(m.Params), token.String())
	}
	if !moved(window()) {
		t.Fatal("with nothing waiting the bot does not move the Collar to the bigger creature; the window shows nothing")
	}
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller: me.ID, SourceCardID: stays, At: game.StepEnd, Cards: []uuid.UUID{token},
		Label: "Echoing Assault — sacrifice the token", Body: effects.SacrificeListedCardsBody,
	})
	if moved(window()) {
		t.Error("the bot moved the Collar onto a creature its own trigger sacrifices at the end step")
	}
}
