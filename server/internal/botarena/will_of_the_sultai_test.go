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

// will_of_the_sultai_test.go is #7788 on a real engine: Will of the
// Sultai's "Put X +1/+1 counters on target creature, where X is the
// number of lands you control" was cast at the biggest creature on the
// table, whoever controlled it. The heuristic's own tests hand the policy
// a declared view; this one starts from the card file, so it fails if the
// declaration is dropped.

const oracleWillOfTheSultai = "951a0e34-e610-477f-b441-6680df55a29b"

func TestWillOfTheSultaiKeepsItsCountersOffOpponents(t *testing.T) {
	// judged55's seed 7855302, round 4: Hakbal on the battlefield, so both
	// bullets are open, and a 24/24 Mossborn Hydra opposite.
	t.Run("own creatures", func(t *testing.T) {
		names := willCastTargets(t, true)
		if len(names) == 0 {
			t.Fatal("the bot did not cast the counters bullet")
		}
		for _, n := range names {
			if n != "Hakbal of the Surging Soul" && n != "Incubation Druid" {
				t.Errorf("the counters go on %s; want a creature of the bot's own", n)
			}
		}
	})
	// judged68's seed 6868106, round 8: no creature of its own, and the
	// counters went at an opposing commander.
	t.Run("no creature of its own", func(t *testing.T) {
		if names := willCastTargets(t, false); len(names) != 0 {
			t.Errorf("the counters go on %v; every creature is an opponent's", names)
		}
	})
}

// willCastTargets is the creatures the heuristic's move puts Will of the
// Sultai's counters on, empty when it does something else.
func willCastTargets(t *testing.T, ownCreatures bool) []string {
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
	creatures := map[string]string{}
	owned := func(p *game.Player, c game.Card) game.Card {
		c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		return c
	}
	put := func(p *game.Player, c game.Card) {
		c = owned(p, c)
		if c.IsCreature() {
			creatures[c.InstanceID.String()] = c.Name
		}
		g.Battlefield.PushTop(c)
	}
	for i := 0; i < 5; i++ {
		put(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	if ownCreatures {
		hakbal := game.NewCommander("Hakbal of the Surging Soul", me.ID)
		hakbal.TypeLine, hakbal.ManaCost, hakbal.Power, hakbal.Toughness = "Legendary Creature — Merfolk Scout", "{2}{G}{U}", 3, 3
		put(me, hakbal)
		put(me, game.Card{Name: "Incubation Druid", TypeLine: "Creature — Elf Druid", ManaCost: "{1}{G}", Power: 0, Toughness: 2})
	}
	for k := 1; k < 4; k++ {
		put(g.Seats[(g.Turn.ActiveSeat+k)%4], game.Card{Name: fmt.Sprintf("Mossborn Hydra %d", k),
			TypeLine: "Creature — Elemental Hydra", ManaCost: "{2}{G}", Power: 8 * k, Toughness: 8 * k})
	}
	will := owned(me, game.Card{Name: "Will of the Sultai", TypeLine: "Sorcery", ManaCost: "{4}{G}", OracleID: oracleWillOfTheSultai})
	me.Hand.PushTop(will)

	pol := heuristic.New()
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	in.Moves = legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	offered := false
	for _, m := range in.Moves {
		offered = offered || m.Source == will.InstanceID && strings.Contains(m.Label, "+1/+1 counters")
	}
	if !offered {
		t.Fatal("no cast with the counters bullet is offered")
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	m := in.Moves[d.Index]
	t.Logf("%s (%s)", m.Label, d.Reason)
	if m.Source != will.InstanceID {
		return nil
	}
	var names []string
	for _, id := range targetsOf(t, m) {
		if n, ok := creatures[id]; ok {
			names = append(names, n)
		}
	}
	return names
}
