package botarena_test

import (
	"context"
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

const oracleRuinousIntrusion = "4f945baa-40a9-4494-b2f9-f1926f3fec84"

// ruinous_intrusion_test.go is #7818 (judged57, seed 7970406, round 5,
// judged-ccd9bbe9-713-s0): Ruinous Intrusion's "put X +1/+1 counters on
// target creature you control" was read with the card's "remove", so the
// pick at the bot's commander was priced as exiling it and the counters
// went on a 0/2 Hornet Nest.

// riTable is four seats in the active seat's first main phase, its hand
// emptied.
func riTable(t *testing.T) (*game.Game, *game.Player) {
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

func riKnown(g *game.Game, p *game.Player, c game.Card) game.Card {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	c.KnownBy = map[uuid.UUID]bool{}
	for _, s := range g.Seats {
		c.KnownBy[s.ID] = true
	}
	return c
}

func TestRuinousIntrusionKeepsItsCountersOffItsWeakestCreature(t *testing.T) {
	if pant, nest := ruinousCounterPicks(t, heuristic.New()); pant < nest {
		t.Errorf("Ruinous Intrusion's counters on Pantlaza priced %.2f, below Hornet Nest's %.2f", pant, nest)
	}
	off := heuristic.New().Config()
	off.BeneficialClauseKeeps = false
	if pant, nest := ruinousCounterPicks(t, heuristic.NewWithConfig(off)); pant >= nest {
		t.Errorf("with BeneficialClauseKeeps off Pantlaza's pick (%.2f) is not below Hornet Nest's (%.2f); the test no longer shows the difference", pant, nest)
	}
}

// ruinousCounterPicks is judged57's seed 7970406 window, cut down: the
// bot's precombat main with Pantlaza (a 4/4 commander) and Hornet Nest
// (a 0/2 defender) on its side, an opposing Sol Ring and Thopter token,
// and Ruinous Intrusion in hand. It returns the best price of a cast that
// puts the counters on Pantlaza and the best of one that puts them on
// Hornet Nest, and checks that a chosen Intrusion does not pick the Nest.
func ruinousCounterPicks(t *testing.T, pol *heuristic.Policy) (pantlaza, nest float64) {
	t.Helper()
	g, me := riTable(t)
	me.Command.Cards = nil
	names := map[string]string{}
	onto := func(p *game.Player, c game.Card) uuid.UUID {
		c = riKnown(g, p, c)
		c.EnteredBattlefieldAt = 1
		g.Battlefield.PushTop(c)
		names[c.InstanceID.String()] = c.Name
		return c.InstanceID
	}
	for i := 0; i < 6; i++ {
		onto(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	cmdr := game.NewCommander("Pantlaza", uuid.Nil)
	cmdr.TypeLine, cmdr.ManaCost, cmdr.Power, cmdr.Toughness = "Legendary Creature — Dinosaur", "{2}{R}{G}{W}", 4, 4
	onto(me, cmdr)
	onto(me, game.Card{Name: "Hornet Nest", TypeLine: "Creature — Insect", ManaCost: "{2}{G}", Power: 0, Toughness: 2})
	onto(g.Seats[(g.Turn.ActiveSeat+1)%4], game.Card{Name: "Thopter", TypeLine: "Token Artifact Creature — Thopter", Power: 1, Toughness: 1})
	onto(g.Seats[(g.Turn.ActiveSeat+3)%4], game.Card{Name: "Sol Ring", TypeLine: "Artifact", ManaCost: "{1}"})
	ri := riKnown(g, me, game.Card{Name: "Ruinous Intrusion", TypeLine: "Instant", ManaCost: "{3}{G}", OracleID: oracleRuinousIntrusion})
	me.Hand.PushTop(ri)
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	in.Moves = moves
	onto2 := func(m legal.Move) string {
		ts := targetsOf(t, m)
		if len(ts) < 2 {
			return ""
		}
		return names[ts[1]]
	}
	pantlaza, nest = -100, -100
	for _, c := range pol.Rank(context.Background(), in) {
		m := moves[c.Index]
		if m.Source != ri.InstanceID {
			continue
		}
		switch onto2(m) {
		case "Pantlaza":
			pantlaza = max(pantlaza, c.Value)
		case "Hornet Nest":
			nest = max(nest, c.Value)
		}
	}
	if pantlaza == -100 || nest == -100 {
		t.Fatal("Ruinous Intrusion is not offered with both counter picks")
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if m := moves[d.Index]; m.Source == ri.InstanceID && onto2(m) == "Hornet Nest" && pol.Config().BeneficialClauseKeeps {
		t.Errorf("the heuristic cast %q", m.Label)
	}
	return pantlaza, nest
}
