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

// will_of_the_sultai_test.go is #7788 (judged55, seed 7855302, round 4):
// Will of the Sultai's "put X +1/+1 counters on target creature" bullet
// declared nothing about its target, so both of its casts in judged55's
// games put the counters on an opponent's creature, once on a Mossborn
// Hydra that was already 24/24.

const oracleWillOfTheSultai = "951a0e34-e610-477f-b441-6680df55a29b"

// precombatTable is four seats in the active seat's first main phase,
// its hand emptied.
func precombatTable(t *testing.T) (*game.Game, *game.Player) {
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

// known is c with every seat knowing it and controlled by p.
func known(g *game.Game, p *game.Player, c game.Card) game.Card {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	c.KnownBy = map[uuid.UUID]bool{}
	for _, s := range g.Seats {
		c.KnownBy[s.ID] = true
	}
	return c
}

func TestWillOfTheSultaiPutsItsCountersOnTheBotsOwnCreature(t *testing.T) {
	if got := willCountersOnOpponent(t, heuristic.New()); got != "" {
		t.Errorf("the heuristic put Will of the Sultai's counters on %s", got)
	}
	off := heuristic.New().Config()
	off.CounterBulletReadsLandX = false
	if got := willCountersOnOpponent(t, heuristic.NewWithConfig(off)); got == "" {
		t.Error("with CounterBulletReadsLandX off the counters went on the bot's own creature; the test no longer shows the difference")
	}
}

// willCountersOnOpponent is judged55's seed 7855302 window: Will of the
// Sultai in hand with Hakbal on the battlefield (so both bullets are
// open), the bot's own creatures and three bigger opposing ones. It
// returns the opposing creature the policy's cast puts the counters on,
// or "" when they go on the bot's own.
func willCountersOnOpponent(t *testing.T, pol *heuristic.Policy) string {
	t.Helper()
	g, me := precombatTable(t)
	onto := func(p *game.Player, c game.Card) uuid.UUID {
		c = known(g, p, c)
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	for i := 0; i < 5; i++ {
		onto(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	cmdr := game.NewCommander("Hakbal of the Surging Soul", uuid.Nil)
	cmdr.TypeLine, cmdr.ManaCost, cmdr.Power, cmdr.Toughness = "Legendary Creature — Merfolk Scout", "{2}{G}{U}", 3, 3
	mine := map[uuid.UUID]bool{onto(me, cmdr): true}
	mine[onto(me, game.Card{Name: "Incubation Druid", TypeLine: "Creature — Elf Druid", ManaCost: "{1}{G}", Power: 0, Toughness: 2})] = true
	for k := 1; k < 4; k++ {
		opp := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		onto(opp, game.Card{Name: fmt.Sprintf("Mossborn Hydra %d", k), TypeLine: "Creature — Elemental Hydra", ManaCost: "{2}{G}", Power: 8 * k, Toughness: 8 * k})
	}
	will := known(g, me, game.Card{Name: "Will of the Sultai", TypeLine: "Sorcery", ManaCost: "{4}{G}", OracleID: oracleWillOfTheSultai})
	me.Hand.PushTop(will)

	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	in.Moves = moves
	offered := 0
	for _, m := range moves {
		if m.Source == will.InstanceID {
			offered++
		}
	}
	if offered == 0 {
		t.Fatal("Will of the Sultai is not offered")
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	m := moves[d.Index]
	if m.Source != will.InstanceID || !strings.Contains(m.Label, "+1/+1 counters") {
		t.Fatalf("the heuristic chose %q (%s); want Will of the Sultai with its counters", m.Label, d.Reason)
	}
	for _, id := range targetsOf(t, m) {
		if c := battlefieldCard(g, id); c != nil && !mine[c.InstanceID] {
			return c.Name
		}
	}
	return ""
}

func battlefieldCard(g *game.Game, id string) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID.String() == id {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}
