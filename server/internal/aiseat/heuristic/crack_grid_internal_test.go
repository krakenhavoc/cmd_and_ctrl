package heuristic

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_grid_internal_test.go pins #7962's crackGrid: on random boards,
// every answer it gives is the one crackKills gives on the same swing and
// home less the same cards.

func TestCrackGridAnswersAsCrackKills(t *testing.T) {
	keywords := []string{"Flying", "Reach", "Trample", "Deathtouch", "Menace", "Vigilance", "Islandwalk"}
	pick := func(r *rand.Rand) []string {
		var out []string
		for _, k := range keywords {
			if r.IntN(4) == 0 {
				out = append(out, k)
			}
		}
		return out
	}
	lethal, checked := 0, 0
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 7962))
		me, opp := uuid.New(), uuid.New()
		var bf []protocol.CardView
		for i := range 1 + r.IntN(9) {
			bf = append(bf, protocol.CardView{
				Name: fmt.Sprintf("Home %d", i), TypeLine: "Creature — Soldier",
				Power: r.IntN(5), Toughness: 1 + r.IntN(6), Abilities: pick(r),
			})
		}
		v := planSeatView(me, bf)
		v.Seats[0].Life = 1 + r.IntN(25)
		v.Seats[0].CommanderDamage = map[string]int{}
		v.Seats = append(v.Seats, protocol.PlayerView{ID: opp.String(), Life: 40})
		for i := range 1 + r.IntN(10) {
			c := protocol.CardView{
				InstanceID: uuid.NewString(), Controller: opp.String(), Owner: opp.String(),
				Name: fmt.Sprintf("Swinger %d", i), TypeLine: "Creature — Beast",
				Power: 1 + r.IntN(7), Toughness: 1 + r.IntN(4), Abilities: pick(r),
			}
			if r.IntN(4) == 0 {
				c.IsCommander = true
				v.Seats[0].CommanderDamage[c.InstanceID] = r.IntN(21)
			}
			v.Battlefield.Cards = append(v.Battlefield.Cards, c)
		}
		if r.IntN(2) == 0 {
			v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
				InstanceID: uuid.NewString(), Controller: me.String(), Owner: me.String(),
				Name: "Island", TypeLine: "Basic Land — Island",
			})
		}
		st := New().newState(aiseat.Input{Seat: me, View: v})
		if r.IntN(5) == 0 {
			ev := *st.myEval
			ev.CantLoseLife = true
			st.myEval = &ev
		}
		var home, theirs []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			switch {
			case !isCreature(c):
			case c.Controller == st.me:
				home = append(home, c)
			default:
				theirs = append(theirs, c)
			}
		}
		g := newCrackGrid(st, theirs, home)
		gones := []*protocol.CardView{nil}
		gones = append(gones, theirs...)
		for _, gone := range gones {
			for _, b := range home {
				swing, id := theirs, ""
				if gone != nil {
					swing, id = withoutCard(theirs, gone), gone.InstanceID
				}
				want := st.crackKills(swing, withoutCard(home, b))
				if got := g.kills(id, b.InstanceID); got != want {
					t.Fatalf("seed %d, %s out of the swing, %s out of home: grid says %v, crackKills %v", seed, id, b.Name, got, want)
				}
				checked++
				if want {
					lethal++
				}
			}
		}
	}
	if lethal == 0 || lethal == checked {
		t.Fatalf("%d of %d asks are lethal: the boards prove nothing", lethal, checked)
	}
}

// TestCrackGridReadsEachPairOnce counts couldBlock's work on the frozen
// crowded board: one answer per blocker costs the pairs once, not once
// per answer.
func TestCrackGridReadsEachPairOnce(t *testing.T) {
	st, theirs, home := answerBoard(t)
	g := newCrackGrid(st, theirs, home)
	pairs := 0
	for _, h := range g.holds {
		pairs += len(h)
	}
	if pairs == 0 {
		t.Fatalf("no attacker is held by any blocker: the board proves nothing")
	}
	for _, b := range home {
		_ = g.kills("", b.InstanceID)
	}
	if len(g.bases) != 1 || len(g.asked) != len(home) {
		t.Errorf("%d bases and %d answers for %d blockers, want 1 and %d", len(g.bases), len(g.asked), len(home), len(home))
	}
}
