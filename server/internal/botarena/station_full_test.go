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

// station_full_test.go is #7819 (judged57, seed 7970100, round 9,
// judged-ebc7d035-1955-s1): Exploration Broodship at 11 charge counters,
// past its highest station number 8, tapped Evercoat Ursine before combat
// for counters that unlock nothing.

const oracleExplorationBroodship = "8a83ecee-092b-456c-803f-a9aaa17c4da9"

func TestStationStopsAtTheHighestStationNumber(t *testing.T) {
	for _, tc := range []struct {
		name    string
		charge  int
		full    bool // the switch
		station bool // want a station
	}{
		{"past its 8+", 11, true, false},
		{"below its 8+", 5, true, true},
		{"past its 8+, switch off", 11, false, true},
	} {
		cfg := heuristic.New().Config()
		cfg.StationStopsWhenFull = tc.full
		if got := broodshipStations(t, heuristic.NewWithConfig(cfg), tc.charge); got != tc.station {
			t.Errorf("%s: stationed=%v, want %v", tc.name, got, tc.station)
		}
	}
}

// broodshipStations sets up the bot's precombat main with Exploration
// Broodship at charge counters and a summoning-sick 3/3 that could station
// it, and reports whether the policy stations.
func broodshipStations(t *testing.T, pol *heuristic.Policy, charge int) bool {
	t.Helper()
	g, me := stationTable(t)
	me.Command.Cards = nil
	onto := func(c game.Card) game.Card {
		c = stationKnown(g, me, c)
		c.EnteredBattlefieldAt = 1
		g.Battlefield.PushTop(c)
		return c
	}
	for i := 0; i < 3; i++ {
		onto(game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	ship := onto(game.Card{Name: "Exploration Broodship", TypeLine: "Artifact — Spacecraft", ManaCost: "{G}", OracleID: oracleExplorationBroodship,
		Counters: map[string]int{"charge": charge}})
	onto(game.Card{Name: "Evercoat Ursine", TypeLine: "Creature — Bear", ManaCost: "{4}{G}", Power: 3, Toughness: 3, SummonedThisTurn: true})
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	in.Moves = moves
	offered := false
	for _, m := range moves {
		if m.Source == ship.InstanceID && strings.Contains(m.Label, "Station") {
			offered = true
		}
	}
	if !offered {
		t.Fatalf("station is not offered at %d charge counters", charge)
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	m := moves[d.Index]
	return m.Source == ship.InstanceID && strings.Contains(m.Label, "Station")
}

// stationTable is four seats in the active seat's first main phase, its
// hand and command zone emptied.
func stationTable(t *testing.T) (*game.Game, *game.Player) {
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
	me.Hand.Cards = nil
	return g, me
}

// stationKnown is c with every seat knowing it, controlled by p.
func stationKnown(g *game.Game, p *game.Player, c game.Card) game.Card {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	c.KnownBy = map[uuid.UUID]bool{}
	for _, s := range g.Seats {
		c.KnownBy[s.ID] = true
	}
	return c
}
