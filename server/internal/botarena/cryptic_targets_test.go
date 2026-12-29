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

// cryptic_targets_test.go — #10008 on a real engine: Cryptic Command's
// "Return target permanent to its owner's hand" is a mode, so the card
// declares no removal of its own, only the bounce mode does
// (RemovesByBounce). RemovalOrdersOwnLast (#7781) read only the card's
// purpose, so the heuristic's TargetOrder ranked the candidates by
// boardValue alone, the bot's own big creatures came first, and the
// enumerator's cap of twelve offers was spent on them. data155 (seed
// 15501000's table, game 64b77f2f turn 18): every bounce offered was
// at the bot's own creature, and it cast Cryptic Command returning its
// own 11/13 commander, Mirko, at an opponent with no creatures.

const oracleCrypticArena = "a3e51a35-09df-4189-b131-08a21e6a557d"

type crypticTable struct {
	g       *game.Game
	me      *game.Player
	cryptic uuid.UUID
	myBig   uuid.UUID
	mine    map[uuid.UUID]bool
}

func newCrypticTable(t *testing.T) crypticTable {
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
	tb := crypticTable{g: g, me: g.Seats[g.Turn.ActiveSeat], mine: map[uuid.UUID]bool{}}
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
	cc := game.Card{Name: "Cryptic Command", TypeLine: "Instant", ManaCost: "{1}{U}{U}{U}", OracleID: oracleCrypticArena,
		InstanceID: uuid.New(), Owner: tb.me.ID, Controller: tb.me.ID}
	known(&cc)
	tb.me.Hand.PushTop(cc)
	tb.cryptic = cc.InstanceID
	for i := 0; i < 4; i++ {
		put(tb.me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	}
	// The bot's side is the biggest on the table, as Mirko's was, so
	// boardValue alone puts every one of them ahead of any opponent's.
	for i := 0; i < 8; i++ {
		id := put(tb.me, game.Card{Name: fmt.Sprintf("Dragon %d", i), TypeLine: "Creature — Dragon", ManaCost: "{5}{U}", Power: 6, Toughness: 6})
		if i == 0 {
			tb.myBig = id
		}
	}
	for k := 1; k < 4; k++ {
		o := g.Seats[(g.Turn.ActiveSeat+k)%len(g.Seats)]
		put(o, game.Card{Name: fmt.Sprintf("Signet %d", k), TypeLine: "Artifact", ManaCost: "{2}"})
		put(o, game.Card{Name: fmt.Sprintf("Anthem %d", k), TypeLine: "Enchantment", ManaCost: "{2}{W}"})
		put(o, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"})
	}
	return tb
}

func (tb crypticTable) input() aiseat.Input {
	return aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(tb.g), tb.me.ID.String()), Seat: tb.me.ID}
}

// crypticBounces counts the offered Cryptic Commands that bounce a
// permanent, by whose permanent they bounce.
func crypticBounces(t *testing.T, cfg heuristic.Config) (opponents, own int) {
	t.Helper()
	tb := newCrypticTable(t)
	pol := heuristic.NewWithConfig(cfg)
	in := tb.input()
	moves := legal.EnumerateForWithOptions(tb.g, tb.me.ID, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	offered := 0
	for _, m := range moves {
		if m.Source != tb.cryptic {
			continue
		}
		offered++
		for _, s := range targetsOf(t, m) {
			id, err := uuid.Parse(s)
			if err != nil {
				t.Fatal(err)
			}
			if tb.mine[id] {
				own++
			} else {
				opponents++
			}
		}
	}
	if offered == 0 {
		t.Fatal("Cryptic Command was not offered")
	}
	return opponents, own
}

func TestCrypticCommandOffersAnOpponentsPermanentToBounce(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.ModeRemovalOrdersOwnLast = false
	if opp, own := crypticBounces(t, off); opp != 0 || own == 0 {
		t.Fatalf("with ModeRemovalOrdersOwnLast off %d bounces took an opponent's permanent and %d the bot's; the test no longer shows #10008", opp, own)
	}
	if opp, own := crypticBounces(t, heuristic.DefaultConfig()); opp == 0 || own != 0 {
		t.Errorf("%d Cryptic Command bounces took an opponent's permanent and %d the bot's own, want every offer at an opponent's", opp, own)
	}
}

// The guard: the switch moves only a source with a removing mode, and
// BaselineConfig orders as before.
func TestModeRemovalOrdersOwnLastLeavesOtherSourcesAlone(t *testing.T) {
	tb := newCrypticTable(t)
	in := tb.input()
	off := heuristic.DefaultConfig()
	off.ModeRemovalOrdersOwnLast = false
	on, was := heuristic.New().TargetOrder(in), heuristic.NewWithConfig(off).TargetOrder(in)
	for _, src := range []uuid.UUID{uuid.Nil, tb.myBig} {
		c := legal.TargetCandidate{ID: tb.myBig, Source: src}
		if a, b := on(c), was(c); a != b {
			t.Errorf("the bot's Dragon from source %v: %.3f with the switch, %.3f without; want the same", src, a, b)
		}
	}
	c := legal.TargetCandidate{ID: tb.myBig, Source: tb.cryptic}
	if a, b := on(c), was(c); a >= b {
		t.Errorf("the bot's Dragon for Cryptic Command: %.3f with the switch, %.3f without; want it ordered later", a, b)
	}
	if heuristic.BaselineConfig().ModeRemovalOrdersOwnLast {
		t.Error("BaselineConfig must order as before")
	}
}
