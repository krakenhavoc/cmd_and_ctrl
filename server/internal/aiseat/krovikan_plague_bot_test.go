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

// krovikan_plague_bot_test.go — #7099, judged-00bb08ee-565-s3 rebuilt on a
// live table (its log is on no branch): Krovikan Plague on the bot's
// commander, in the bot's own upkeep, through the real catalog, enumerator
// and view. Its row deals 1 damage, puts a -0/-1 counter on the enchanted
// creature and taps it. While the row declared no damage, the ping at a
// 3/3 was priced as removing it, and the bot tapped its commander for it.
func TestHeuristicDoesNotPingACreatureItCannotKillWithKrovikanPlague(t *testing.T) {
	g := newSettledTable(t, 7099)
	advanceToStep(t, g, game.StepUpkeep)
	me := g.Seats[g.Turn.ActiveSeat]
	them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	everyone := seatIDs(g)
	var plague, teysa, thief, horde uuid.UUID
	g.WithWriteLock(func() {
		for _, s := range g.Seats {
			s.Hand.Cards = nil
			s.Command.Cards = nil
		}
		put := func(owner *game.Player, c game.Card) uuid.UUID {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), owner.ID, owner.ID
			c.AddKnowersAll(everyone)
			g.Battlefield.PushTop(c)
			return c.InstanceID
		}
		teysa = put(me, game.Card{Name: "Test Oligarch", TypeLine: "Legendary Creature — Human", ManaCost: "{2}{W}{B}", Colors: []string{"W", "B"}, Power: 2, Toughness: 3})
		plague = put(me, game.Card{Name: "Krovikan Plague", OracleID: "609c3b1c-d9ad-4616-b685-52b85528fde8", TypeLine: "Enchantment — Aura", ManaCost: "{2}{B}", Colors: []string{"B"}})
		thief = put(them, game.Card{Name: "Test Thief", TypeLine: "Creature — Cat Rogue", ManaCost: "{2}{G}", Colors: []string{"G"}, Power: 3, Toughness: 3})
		horde = put(them, game.Card{Name: "Test Horde", TypeLine: "Creature — Zombie", ManaCost: "{4}{B}", Colors: []string{"B"}, Power: 3, Toughness: 4})
		if err := g.AttachForEffect(plague, game.TargetRef{Kind: game.TargetCard, ID: teysa}); err != nil {
			t.Fatal(err)
		}
	})
	g.BumpLayerVersionForTest()

	moves := legal.EnumerateFor(g, me.ID)
	view := protocol.ViewOfGameFor(g, me.ID.String())
	in := aiseat.Input{View: view, Moves: moves, Seat: me.ID}
	price := func(in aiseat.Input) map[uuid.UUID]float64 {
		out := map[uuid.UUID]float64{}
		for _, c := range heuristic.New().Rank(context.Background(), in) {
			m := in.Moves[c.Index]
			if m.Kind != legal.KindActivate || m.Source != plague {
				continue
			}
			for _, id := range targetIDs(t, m) {
				out[id] = c.Value
				t.Logf("%+.2f %s", c.Value, m.Label[strings.LastIndex(m.Label, "targeting"):])
			}
		}
		return out
	}
	// Without the declaration the same picks are removal.
	undeclared := protocol.ViewOfGameFor(g, me.ID.String())
	for i := range undeclared.Battlefield.Cards {
		if c := &undeclared.Battlefield.Cards[i]; c.InstanceID == plague.String() {
			for j := range c.ActivatedAbilities {
				c.ActivatedAbilities[j].Purpose = nil
			}
		}
	}
	t.Log("undeclared:")
	if v := price(aiseat.Input{View: undeclared, Moves: moves, Seat: me.ID}); v[thief] <= 0 {
		t.Errorf("without the declaration the ping at the 3/3 is priced %+.2f; the test no longer shows the difference", v[thief])
	}
	t.Log("declared:")
	declared := price(in)
	for _, id := range []uuid.UUID{thief, horde} {
		v, ok := declared[id]
		if !ok {
			t.Fatal("the ping at a creature was not offered")
		}
		if v >= 0 {
			t.Errorf("a ping that kills nothing is priced %+.2f, want less than passing: it taps the enchanted creature", v)
		}
	}
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if m := moves[d.Index]; m.Kind == legal.KindActivate {
		t.Errorf("the bot chose %q (%s), want no ping", m.Label, d.Reason)
	}
}
