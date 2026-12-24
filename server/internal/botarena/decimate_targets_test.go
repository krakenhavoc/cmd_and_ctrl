package botarena_test

import (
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

// decimate_targets_test.go — #7781 on a real engine: Decimate ("destroy
// target artifact, target creature, target enchantment, and target land")
// against three opponents with artifacts, creatures, enchantments and
// lands. The artifact × creature × enchantment prefixes fill the
// enumerator's budget, so each gets one land, the first in the
// heuristic's TargetOrder. Ranked by boardValue alone that was the bot's
// own land (data64: seeds 7964105 and 7964101, every offer at its own
// Forest or Wooded Ridgeline).

const oracleDecimateArena = "a4e5693f-12a0-451e-818d-d6efc7b4ed25"

type decimateTable struct {
	g        *game.Game
	me       *game.Player
	decimate uuid.UUID
	myLand   uuid.UUID
	myGiant  uuid.UUID
	mine     map[uuid.UUID]bool
}

func newDecimateTable(t *testing.T) decimateTable {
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
	tb := decimateTable{g: g, me: g.Seats[g.Turn.ActiveSeat], mine: map[uuid.UUID]bool{}}
	tb.me.Hand.Cards = nil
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
		if p == tb.me {
			tb.mine[c.InstanceID] = true
		}
		return c.InstanceID
	}
	dec := game.Card{Name: "Decimate", TypeLine: "Sorcery", ManaCost: "{2}{R}{G}", OracleID: oracleDecimateArena,
		InstanceID: uuid.New(), Owner: tb.me.ID, Controller: tb.me.ID}
	known(&dec)
	tb.me.Hand.PushTop(dec)
	tb.decimate = dec.InstanceID
	for i := 0; i < 2; i++ {
		tb.myLand = put(tb.me, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
		put(tb.me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	}
	tb.myGiant = put(tb.me, game.Card{Name: "Giant", TypeLine: "Creature — Giant", ManaCost: "{4}{R}", Power: 5, Toughness: 5})
	for k := 1; k < 4; k++ {
		o := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		put(o, game.Card{Name: fmt.Sprintf("Signet %d", k), TypeLine: "Artifact", ManaCost: "{2}"})
		put(o, game.Card{Name: fmt.Sprintf("Bear %d", k), TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		put(o, game.Card{Name: fmt.Sprintf("Anthem %d", k), TypeLine: "Enchantment", ManaCost: "{2}{W}"})
		put(o, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"})
	}
	return tb
}

func (tb decimateTable) input() aiseat.Input {
	return aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
}

// decimateLands counts the offered Decimates by whose land they destroy.
func decimateLands(t *testing.T, cfg heuristic.Config) (opponents, own int) {
	t.Helper()
	tb := newDecimateTable(t)
	pol := heuristic.NewWithConfig(cfg)
	in := tb.input()
	moves := legal.EnumerateForWithOptions(tb.g, tb.me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	for _, m := range moves {
		if m.Source != tb.decimate {
			continue
		}
		ids := targetsOf(t, m)
		if len(ids) != 4 {
			t.Fatalf("%q names %d targets, want 4", m.Label, len(ids))
		}
		land, err := uuid.Parse(ids[3])
		if err != nil {
			t.Fatal(err)
		}
		if tb.mine[land] {
			own++
		} else {
			opponents++
		}
	}
	if opponents+own == 0 {
		t.Fatal("Decimate was not offered")
	}
	return opponents, own
}

func TestDecimateOffersAnOpponentsLand(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.RemovalOrdersOwnLast = false
	if opp, own := decimateLands(t, off); opp != 0 || own == 0 {
		t.Fatalf("with RemovalOrdersOwnLast off %d offers took an opponent's land and %d the bot's; the test no longer shows #7781", opp, own)
	}
	if opp, own := decimateLands(t, heuristic.DefaultConfig()); opp == 0 || own != 0 {
		t.Errorf("%d Decimate offers took an opponent's land and %d the bot's own, want every offer at an opponent's", opp, own)
	}
}

// The guard: a source that is not a removal cast keeps the order it had,
// so a pump or an equip still reaches the bot's own creature first.
func TestRemovalOrdersOwnLastLeavesOtherSourcesAlone(t *testing.T) {
	tb := newDecimateTable(t)
	in := tb.input()
	off := heuristic.DefaultConfig()
	off.RemovalOrdersOwnLast = false
	on, was := heuristic.New().TargetOrder(in), heuristic.NewWithConfig(off).TargetOrder(in)
	for _, src := range []uuid.UUID{uuid.Nil, tb.myGiant} {
		c := legal.TargetCandidate{ID: tb.myGiant, Source: src}
		if a, b := on(c), was(c); a != b {
			t.Errorf("the bot's Giant from source %v: %.3f with the switch, %.3f without; want the same", src, a, b)
		}
	}
	if a, b := on(legal.TargetCandidate{ID: tb.myGiant, Source: tb.decimate}), was(legal.TargetCandidate{ID: tb.myGiant, Source: tb.decimate}); a >= b {
		t.Errorf("the bot's Giant for Decimate: %.3f with the switch, %.3f without; want it ordered later", a, b)
	}
	if heuristic.BaselineConfig().RemovalOrdersOwnLast {
		t.Error("BaselineConfig must order as before")
	}
}
