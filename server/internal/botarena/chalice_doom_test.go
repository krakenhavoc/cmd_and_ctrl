package botarena_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chalice_doom_test.go — #7855 on a real engine. Seat A casts Swords to
// Plowshares at the bot's Grizzly Bears, and seat C's Chalice of the
// Void, on one charge counter, triggers above it: "counter that spell".
// The bot holds Viscera Seer ("Sacrifice a creature: Scry 1"). Read as
// doomed, the Bears go to the Seer "dying anyway"; the Chalice counters
// the Swords, so they were not dying (judged-87d7bae7-1325-s0, where it
// was Drowner of Hope).

const (
	oracleChaliceArena = "74027ba4-a6ba-4696-baf1-60ef0b27ee0a"
	oracleSwordsArena  = "b1544f21-7e98-461b-aed5-e748b0168c52"
	oracleSeerArena    = "f82a4e85-526d-4456-b700-7760043a31be"
)

func chaliceSwordsTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	mySeat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me := g.Seats[mySeat]
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	chalice := effectstest.PushCatalogPermanent(g, third.ID, "Chalice of the Void", "Artifact", oracleChaliceArena, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Viscera Seer", "Creature — Vampire Wizard", oracleSeerArena, false)
	bears := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: bears, Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == chalice {
			c.Counters = map[string]int{game.CounterCharge: 1}
		}
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	active := g.Seats[g.Turn.ActiveSeat]
	swords := uuid.New()
	active.Hand.PushTop(game.Card{InstanceID: swords, Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}",
		OracleID: oracleSwordsArena, Owner: active.ID, Controller: active.ID})
	if err := g.CastSpell(active.ID, swords, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bears}}}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4 && g.Turn.PriorityHolder != mySeat; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn.PriorityHolder != mySeat {
		t.Fatal("the bot never got priority over the Swords")
	}
	return g, me, swords, bears
}

func TestChaliceCountersSwordsSoTheBearsAreNotDyingAnyway(t *testing.T) {
	g, me, swords, bears := chaliceSwordsTable(t)
	view := protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String())
	named := false
	for _, it := range view.StackItems {
		if it.CountersSpell != "" {
			if it.CountersSpell != swords.String() {
				t.Fatalf("%q names %s; want the Swords %s", it.Label, it.CountersSpell, swords)
			}
			named = true
		}
	}
	if !named {
		t.Fatalf("no stack item names the Swords as countered: %+v", view.StackItems)
	}
	decide := func(cfg heuristic.Config) (bool, string) {
		in := aiseat.Input{View: view, Seat: me.ID}
		pol := heuristic.NewWithConfig(cfg)
		moves := legal.EnumerateForWithOptions(g, me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
		in.Moves = moves
		d, err := pol.Decide(t.Context(), in)
		if err != nil {
			t.Fatal(err)
		}
		if d.Index < 0 || d.Index >= len(moves) {
			return false, d.Reason
		}
		m := moves[d.Index]
		return m.Kind == legal.KindActivate && strings.Contains(string(m.Params), bears.String()), m.Label + " — " + d.Reason
	}
	if sacs, got := decide(heuristic.DefaultConfig()); sacs {
		t.Errorf("the bot sacrificed the Bears under a Swords the Chalice counters: %s", got)
	}
	off := heuristic.DefaultConfig()
	off.DoomSkipsCounteredSpells = false
	if sacs, got := decide(off); !sacs {
		t.Errorf("with DoomSkipsCounteredSpells off the bot kept the Bears (%s); the test no longer shows #7855", got)
	}
}
