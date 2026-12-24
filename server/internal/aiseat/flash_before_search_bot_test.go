package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6696: the real catalog, view and enumerator. An opponent cracks Polluted
// Delta; the bot holds Archivist of Oghma with the mana up and casts it
// before the search resolves. With FlashBeforeSearch off it holds it.
func TestHeuristicFlashesArchivistBeforeAFetch(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		g := newSettledTable(t, 6696)
		advanceToStep(t, g, game.StepPrecombatMain)
		them := g.Seats[g.Turn.ActiveSeat]
		me := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		delta, archivist := uuid.New(), uuid.New()
		known := map[uuid.UUID]bool{me.ID: true, them.ID: true}
		g.WithWriteLock(func() {
			for _, s := range g.Seats {
				s.Hand.Cards = nil
				s.Command.Cards = nil
			}
			g.Battlefield.PushTop(game.Card{InstanceID: delta, Name: "Polluted Delta", OracleID: "ef86989d-ce80-4e55-aece-7d11710eeffa",
				TypeLine: "Land", Owner: them.ID, Controller: them.ID, KnownBy: known})
			for range 3 {
				g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Plains", TypeLine: "Basic Land — Plains",
					Owner: me.ID, Controller: me.ID, KnownBy: known})
			}
			me.Hand.Cards = []game.Card{{InstanceID: archivist, Name: "Archivist of Oghma", OracleID: "08b13e1f-27ca-40a8-b5ed-88ac933d24bf",
				TypeLine: "Creature — Halfling Cleric", ManaCost: "{1}{W}", Power: 2, Toughness: 2,
				Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true}}}
		})
		g.BumpLayerVersionForTest()
		if err := g.ActivateCatalogAbility(them.ID, delta, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
		moves := legal.EnumerateFor(g, me.ID)
		cfg := heuristic.DefaultConfig()
		cfg.FlashBeforeSearch = enabled
		d, err := heuristic.NewWithConfig(cfg).Decide(context.Background(),
			aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: moves})
		if err != nil {
			t.Fatal(err)
		}
		if got := moves[d.Index].Label; strings.Contains(got, "Archivist") != enabled {
			t.Errorf("FlashBeforeSearch %v: chose %q (%s)", enabled, got, d.Reason)
		}
	}
}
