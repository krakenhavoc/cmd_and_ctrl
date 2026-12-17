package botarena_test

import (
	"context"
	"encoding/json"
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

// windgrace_targets_test.go — #6716, the whole chain on a real engine:
// Lord Windgrace's −11 ("Destroy up to six target nonland permanents,
// then create six 2/2 green Cat Warrior creature tokens with forestwalk")
// over a board of twelve opposing creatures. The enumerator, ranked by
// the heuristic's own TargetOrder, offers the fullest opposing set inside
// its cap, and the heuristic takes it: six opposing permanents, none of
// its own. Before #6716 only single picks were offered, and the bot
// destroyed one permanent (lost games E 5014 un, E 5015 un, E 5017 un,
// E 5008 un of #3615 round 9).

const oracleLordWindgraceArena = "38a55562-1e2d-4240-9454-219a4a25d38d"

func TestWindgraceMinusElevenDestroysSixOpposingPermanents(t *testing.T) {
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
	put := func(p *game.Player, c game.Card) uuid.UUID {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	wg := put(me, game.Card{
		Name: "Lord Windgrace", TypeLine: "Legendary Planeswalker — Windgrace",
		ManaCost: "{2}{B}{R}{G}", OracleID: oracleLordWindgraceArena,
		Counters: map[string]int{"loyalty": 11},
	})
	mine := map[string]bool{wg.String(): true}
	for i := 0; i < 2; i++ {
		mine[put(me, game.Card{Name: fmt.Sprintf("Mine %d", i), TypeLine: "Creature — Elf", ManaCost: "{1}{G}", Power: 2, Toughness: 2}).String()] = true
	}
	for k := 1; k < 4; k++ {
		opp := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		for i := 0; i < 4; i++ {
			put(opp, game.Card{Name: fmt.Sprintf("Beast %d-%d", k, i), TypeLine: "Creature — Beast", ManaCost: "{3}{G}{G}", Power: 2 + i, Toughness: 2 + i})
		}
	}

	pol := heuristic.New()
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	in.Moves = moves
	best := 0
	for _, m := range moves {
		if m.Source == wg && strings.Contains(m.Label, "−11") {
			best = max(best, len(targetsOf(t, m)))
		}
	}
	if best < 6 {
		t.Fatalf("the largest −11 offered names %d targets; want six", best)
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	m := moves[d.Index]
	if m.Source != wg || !strings.Contains(m.Label, "−11") {
		t.Fatalf("the heuristic chose %q; want Windgrace's −11", m.Label)
	}
	ids := targetsOf(t, m)
	if len(ids) != 6 {
		t.Errorf("the −11 names %d targets; want six", len(ids))
	}
	for _, id := range ids {
		if mine[id] {
			t.Errorf("the −11 names the bot's own permanent %s", id)
		}
	}
}

func targetsOf(t *testing.T, m legal.Move) []string {
	t.Helper()
	var p struct {
		Targets []struct {
			ID string `json:"id"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(p.Targets))
	for _, tg := range p.Targets {
		out = append(out, tg.ID)
	}
	return out
}
