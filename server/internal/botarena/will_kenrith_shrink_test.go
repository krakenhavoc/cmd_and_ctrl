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

// will_kenrith_shrink_test.go — #9873 on a real engine: Will Kenrith's
// +2 ("up to two target creatures each have base power and toughness 0/3
// and lose all abilities") with one opposing creature worth shrinking and
// two of the bot's own beside it. Before the clause was declared Harmful,
// the flat OwnPermanentTarget priced an own pick at +0.40, so the bot
// filled the second "up to" slot with its own Hellrider (judged124, seed
// 12400200 round 19: Kenrith on 3 life turned its own attacker into a
// 0/3 before combat).

const oracleWillKenrithArena = "20dbfc9a-172e-4065-bfde-d40de3131787"

func TestWillKenrithPlusTwoLeavesTheBotsOwnCreatures(t *testing.T) {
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
	me.Life = 3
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
	will := put(me, game.Card{
		Name: "Will Kenrith", TypeLine: "Legendary Planeswalker — Will",
		ManaCost: "{4}{U}{U}", OracleID: oracleWillKenrithArena,
		Counters: map[string]int{"loyalty": 4},
	})
	mine := map[string]string{}
	for _, c := range []game.Card{
		{Name: "Hellrider", TypeLine: "Creature — Devil", ManaCost: "{2}{R}{R}", Power: 3, Toughness: 3},
		{Name: "Firebrand Archer", TypeLine: "Creature — Human Archer", ManaCost: "{1}{R}", Power: 2, Toughness: 1},
	} {
		mine[put(me, c).String()] = c.Name
	}
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	soldier := put(opp, game.Card{Name: "Soldier", TypeLine: "Creature — Soldier", ManaCost: "{2}{W}", Power: 4, Toughness: 2})

	pol := heuristic.New()
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String()), Seat: me.ID}
	moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	in.Moves = moves
	pairs := 0
	for _, m := range moves {
		if m.Source != will || !strings.Contains(m.Label, "+2") {
			continue
		}
		ids := targetsOf(t, m)
		if len(ids) == 2 && (mine[ids[0]] != "") != (mine[ids[1]] != "") {
			pairs++
		}
	}
	if pairs == 0 {
		t.Fatal("no +2 pairing the Soldier with a creature of the bot's own was offered; the test no longer shows #9873")
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	m := moves[d.Index]
	if m.Source != will || !strings.Contains(m.Label, "+2") {
		t.Fatalf("the heuristic chose %q; want Will Kenrith's +2 at the Soldier", m.Label)
	}
	ids := targetsOf(t, m)
	hitSoldier := false
	for _, id := range ids {
		if name := mine[id]; name != "" {
			t.Errorf("the +2 names the bot's own %s (%q)", name, m.Label)
		}
		hitSoldier = hitSoldier || id == soldier.String()
	}
	if !hitSoldier {
		t.Errorf("the +2 does not name the opposing Soldier (%q)", m.Label)
	}
}
