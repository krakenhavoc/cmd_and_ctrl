package heuristic_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_rest_memo_test.go — perf8: the first-equip host table is worked
// out once a state for each Equipment row (attach_rest_memo.go), and every
// move in the window is priced as it was without it.

func attachRestOnce(on bool) *heuristic.Policy { return attachRestOnceAt(on, true) }

// attachRestOnceAt is attachRestOnce with Config.FirstEquipAtRest set, so
// the table's other reader (attachHostShortfall's gains) is asked too.
func attachRestOnceAt(on, atRest bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.AttachRestOnce = on
	c.FirstEquipAtRest = atRest
	return heuristic.NewWithConfig(c)
}

var restMemoGrants = []string{
	"Equipped creature gets +2/+2 and has protection from red and from blue.",
	"Equipped creature gets +1/+1 and has flying.",
	"Equipped creature gets +3/+0.",
	"Equipped creature has haste and shroud.",
	"Equipped creature gets +2/+1 and has trample.",
	"Equipped creature gets +1/+0 and has first strike and lifelink.",
	"Equipped creature can't be blocked.",
}

var restMemoKeywords = []string{"flying", "haste", "trample", "vigilance", "first strike", "lifelink", "menace", "deathtouch"}

// equipHostsBoard is a main phase of the bot's with n creatures of its own, one
// to three Equipment (one of them maybe on a creature already), opponents
// with blockers, and an equip of each Equipment onto each creature.
func equipHostsBoard(t *testing.T, r *rand.Rand, n int) aiseat.Input {
	t.Helper()
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)}
	step := []string{"precombat_main", "postcombat_main"}[r.IntN(2)]
	var cards []protocol.CardView
	var mine []protocol.CardView
	for i := range n {
		var opts []cardOpt
		if r.IntN(3) == 0 {
			opts = append(opts, keywords(restMemoKeywords[r.IntN(len(restMemoKeywords))]))
		}
		if r.IntN(4) == 0 {
			opts = append(opts, sick())
		}
		if i == 0 && r.IntN(2) == 0 {
			opts = append(opts, commander())
		}
		c := creature(cardID(100+i), 0, fmt.Sprintf("Soldier %d", i), 1+r.IntN(6), 1+r.IntN(6), opts...)
		mine = append(mine, c)
		cards = append(cards, c)
	}
	for i := range 2 + r.IntN(5) {
		var opts []cardOpt
		if r.IntN(3) == 0 {
			opts = append(opts, keywords(restMemoKeywords[r.IntN(len(restMemoKeywords))]))
		}
		cards = append(cards, creature(cardID(200+i), 1+r.IntN(2), fmt.Sprintf("Ogre %d", i), 1+r.IntN(6), 1+r.IntN(6), opts...))
	}
	for i := range 4 + r.IntN(4) {
		cards = append(cards, land(cardID(300+i), 0))
	}
	in := input(0, protocol.GameView{}, passMove(0))
	for e := range 1 + r.IntN(3) {
		id := cardID(400 + e)
		eq := grantingEquipment(id, fmt.Sprintf("Sword %d", e), fmt.Sprintf("{%d}", r.IntN(4)),
			restMemoGrants[r.IntN(len(restMemoGrants))])
		if e == 0 && r.IntN(3) == 0 {
			attachedToCard(mine[r.IntN(len(mine))].InstanceID)(&eq)
		}
		cards = append(cards, eq)
		for _, c := range mine {
			in.Moves = append(in.Moves, equipOnto(t, id, c.InstanceID, eq.Name+" onto "+c.Name))
		}
	}
	in.View = newView(seats, withTurn(5+r.IntN(6), 0, step), withBattlefield(cards...))
	return in
}

// Every move's value and reason, with the table and without, on fresh
// boards: the table changes how long a window takes, never what it does.
func TestAttachRestOnceRanksEveryMoveAsBefore(t *testing.T) {
	seed := rand.Uint64()
	r := rand.New(rand.NewPCG(seed, 8))
	for deal := range 60 {
		atRest := deal%3 != 0
		on, off := attachRestOnceAt(true, atRest), attachRestOnceAt(false, atRest)
		in := equipHostsBoard(t, r, 2+r.IntN(8))
		got, want := on.Rank(t.Context(), in), off.Rank(t.Context(), in)
		if len(got) != len(want) {
			t.Fatalf("seed %d deal %d: %d candidates with the table, %d without", seed, deal, len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("seed %d deal %d, candidate %d: with the table %+v (%s), without %+v (%s)", seed, deal, i,
					got[i], in.Moves[got[i].Index].Label, want[i], in.Moves[want[i].Index].Label)
			}
		}
		dOn, dOff := decide(t, on, in), decide(t, off, in)
		if dOn.Index != dOff.Index || dOn.Reason != dOff.Reason {
			t.Fatalf("seed %d deal %d: with the table %q (%s), without %q (%s)", seed, deal,
				in.Moves[dOn.Index].Label, dOn.Reason, in.Moves[dOff.Index].Label, dOff.Reason)
		}
	}
}

// The default policy has the table on; the baseline does not.
func TestAttachRestOnceIsOnInTheDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().AttachRestOnce {
		t.Error("AttachRestOnce is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().AttachRestOnce {
		t.Error("AttachRestOnce is on in BaselineConfig")
	}
}

// Many hosts: an equip move per creature, and the table makes the window
// linear in them (go test -bench AttachRest).
func BenchmarkAttachRestEquipWindow(b *testing.B) {
	t := &testing.T{}
	r := rand.New(rand.NewPCG(8, 8))
	in := equipHostsBoard(t, r, 9)
	for _, on := range []bool{false, true} {
		b.Run(fmt.Sprintf("AttachRestOnce=%v", on), func(b *testing.B) {
			p := attachRestOnce(on)
			for b.Loop() {
				p.Rank(b.Context(), in)
			}
		})
	}
}
