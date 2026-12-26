package legal

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8398: keepLocks is asked once per announcement of a cast, and a
// targeted spell on a wide board is one announcement per target. Every
// one of them asked the same lock list again, up to nine planner runs
// with the held-card climb apiece, so the cost of one enumeration grew
// with the number of creatures on the table: seed 1029's four-seat game
// ran five minutes and spent three quarters of it here. The pass now
// answers each payment once (enumerator.keepMemo). These tests pin that
// the answer is the same and that its cost no longer grows with targets.

// keepMurderOracle is Murder's oracle ID ("Destroy target creature."),
// whose catalog row the test binary's cards import registers.
const keepMurderOracle = "938b4e2c-88d9-4637-bc00-e228920c9a78"

// keepTargetBoard is keepWideBoard with Murder in hand and `creatures`
// more creatures for it to target among the opponents.
func keepTargetBoard(tb testing.TB, creatures int) (*game.Game, *game.Player) {
	tb.Helper()
	g, me := keepWideBoard(tb, 2)
	for i := range creatures {
		opp := g.Seats[(g.Turn.ActiveSeat+1+i%3)%4]
		c := memoSquirrel()
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = opp.ID, opp.ID
		g.Battlefield.Cards = append(g.Battlefield.Cards, c)
	}
	murder := game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: keepMurderOracle}
	murder.InstanceID = uuid.New()
	murder.Owner, murder.Controller = me.ID, me.ID
	murder.KnownBy = map[uuid.UUID]bool{me.ID: true}
	me.Hand.PushTop(murder)
	return g, me
}

// enumerateKeepPass is one enumeration with the keep hook, with or
// without the pass's keepLocks memo, and how many lock lists it worked
// out rather than read back.
func enumerateKeepPass(tb testing.TB, g *game.Game, seat uuid.UUID, memo bool) ([]Move, int) {
	tb.Helper()
	var out []Move
	asked := 0
	g.ReadSnapshot(func() {
		e := newEnumerator(g, seat, Options{KeepManaSources: keepPrice}.withDefaults())
		if e == nil {
			tb.Fatalf("no enumerator for the seat")
		}
		e.noKeepMemo = !memo
		e.run()
		out, asked = e.out, e.keepAsked
	})
	return out, asked
}

func murderMoves(moves []Move) int {
	n := 0
	for _, m := range moves {
		if m.Type == TypeCastSpell && strings.HasPrefix(m.Label, "Cast Murder") {
			n++
		}
	}
	return n
}

// The memo changes no lock list and no move.
func TestKeepLocksPassMemoChangesNoMove(t *testing.T) {
	for _, creatures := range []int{0, 12} {
		t.Run(fmt.Sprintf("creatures=%d", creatures), func(t *testing.T) {
			g, me := keepTargetBoard(t, creatures)
			with, _ := enumerateKeepPass(t, g, me.ID, true)
			without, _ := enumerateKeepPass(t, g, me.ID, false)
			if murderMoves(with) == 0 {
				t.Fatalf("Murder was never offered; the test proves nothing (%v)", moveLabels(with))
			}
			lw, lo := lockLists(t, with), lockLists(t, without)
			locked := 0
			for _, l := range lw {
				locked += len(l)
			}
			if locked == 0 {
				t.Fatalf("no cast locked anything; the test proves nothing (%v)", lw)
			}
			if !reflect.DeepEqual(lw, lo) {
				t.Fatalf("the pass memo changed the locks:\nwith    %v\nwithout %v", lw, lo)
			}
			if !reflect.DeepEqual(with, without) {
				t.Fatalf("the pass memo changed the moves:\nwith    %v\nwithout %v", moveLabels(with), moveLabels(without))
			}
		})
	}
}

// The lock lists one enumeration works out do not grow with the number
// of creatures a targeted spell may target: 40 more targets (as many
// Murder moves as the target cap lets through) ask exactly what none do.
// Without the memo each move asked again.
func TestKeepLocksCostDoesNotGrowWithTargets(t *testing.T) {
	g0, me0 := keepTargetBoard(t, 0)
	g40, me40 := keepTargetBoard(t, 40)
	moves0, asked0 := enumerateKeepPass(t, g0, me0.ID, true)
	moves40, asked40 := enumerateKeepPass(t, g40, me40.ID, true)
	m0, m40 := murderMoves(moves0), murderMoves(moves40)
	if m40 <= m0 {
		t.Fatalf("Murder moves: %d with no extra creature, %d with 40; want more", m0, m40)
	}
	if asked40 != asked0 {
		t.Fatalf("lock lists worked out: %d with no extra creature, %d with 40 more targets; want the same", asked0, asked40)
	}
	_, unmemo40 := enumerateKeepPass(t, g40, me40.ID, false)
	if unmemo40 < asked40+(m40-m0) {
		t.Fatalf("without the memo 40 more targets asked %d lock lists against %d; the test no longer sees the cost it bounds", unmemo40, asked40)
	}
}

// BenchmarkKeepLocksTargets times one enumeration with the keep hook and
// a targeted spell beside 40 targets: "passmemo" is #8398, "nopassmemo"
// the per-move lock lists before it.
func BenchmarkKeepLocksTargets(b *testing.B) {
	g, me := keepTargetBoard(b, 40)
	for _, memo := range []bool{true, false} {
		name := "passmemo"
		if !memo {
			name = "nopassmemo"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_, _ = enumerateKeepPass(b, g, me.ID, memo)
			}
		})
	}
}
