package botarena_test

import (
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

// arc_trail_targets_test.go — #6848 on a real engine: Arc Trail ("2
// damage to any target and 1 damage to any other target") over twelve
// opposing creatures, with the bot the table's top threat. The capped
// enumeration gives each first pick one second pick, the first in the
// heuristic's TargetOrder; before Config.OwnSeatLast that was the bot's
// own seat, so every "creature and …" pair ended at the caster.

const oracleArcTrailArena = "f1c26b25-371e-4fbf-a43d-7fd59a364d3a"

func arcTrailPairs(t *testing.T, cfg heuristic.Config) (creatureAndOpponent, creatureAndSelf int) {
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
	known := func(c *game.Card) {
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	put := func(p *game.Player, c game.Card) uuid.UUID {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		known(&c)
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	arc := game.Card{Name: "Arc Trail", TypeLine: "Sorcery", ManaCost: "{1}{R}", OracleID: oracleArcTrailArena,
		InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
	known(&arc)
	me.Hand.PushTop(arc)
	for i := 0; i < 2; i++ {
		put(me, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	}
	// The bot is the table's top threat: four 8/8s against 2/2s.
	for i := 0; i < 4; i++ {
		put(me, game.Card{Name: fmt.Sprintf("Giant %d", i), TypeLine: "Creature — Giant", ManaCost: "{6}{R}{R}", Power: 8, Toughness: 8})
	}
	opp := map[string]bool{}
	for k := 1; k < 4; k++ {
		o := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		opp[o.ID.String()] = true
		for i := 0; i < 4; i++ {
			put(o, game.Card{Name: fmt.Sprintf("Bear %d-%d", k, i), TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		}
	}
	pol := heuristic.NewWithConfig(cfg)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	seen := 0
	for _, m := range moves {
		if m.Source != arc.InstanceID {
			continue
		}
		seen++
		ids := targetsOf(t, m)
		if len(ids) != 2 || !strings.Contains(m.Label, "Bear") {
			continue
		}
		switch {
		case opp[ids[1]]:
			creatureAndOpponent++
		case ids[1] == me.ID.String():
			creatureAndSelf++
		}
	}
	if seen == 0 {
		t.Fatal("Arc Trail was not offered")
	}
	return creatureAndOpponent, creatureAndSelf
}

func TestArcTrailOffersACreatureAndAnOpponent(t *testing.T) {
	co, cs := arcTrailPairs(t, heuristic.DefaultConfig())
	if co == 0 {
		t.Errorf("no Arc Trail pair offered a creature and an opponent (%d ended at the bot)", cs)
	}
	off := heuristic.DefaultConfig()
	off.OwnSeatLast = false
	if co, cs := arcTrailPairs(t, off); co != 0 || cs == 0 {
		t.Errorf("with OwnSeatLast off %d creature-and-opponent and %d creature-and-self pairs were offered; the test no longer shows #6848", co, cs)
	}
}
