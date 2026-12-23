package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// perf9 (#3615): a dear plan reads its candidates into a reused buffer
// instead of a fresh copy of the memo's gather on every payment. The
// candidates, and so the plan, must be the ones the fresh copy gave, for
// every exclusion form, and one plan's sort and stamps must never reach
// the next plan's candidates or the memo's entry.
func TestGatherIntoAReusedBufferIsTheGather(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	put := func(c Card) uuid.UUID {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = p.ID, p.ID
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	forest := put(Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	island := put(Card{Name: "Island", TypeLine: "Basic Land — Island"})
	put(Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	treasure := put(Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure", ManaAbilities: []ManaAbilityShape{{
		TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color",
	}}})

	sets := []map[uuid.UUID]bool{
		nil,
		{forest: true},
		{treasure: false},
		{island: true, treasure: true},
		{forest: false, island: false},
		{forest: true, island: true, treasure: true},
	}
	costs := []string{"{G}", "{1}{U}", "{2}", "{B}{G}", "{3}{U}"}
	g.WithWriteLock(func() {
		memo := NewManaSourceMemo(g)
		var buf []tapSource
		for round := 0; round < 2; round++ {
			for _, excluded := range sets {
				plain := &autoTapWish{g: g, controller: p.ID}
				via := &autoTapWish{g: g, controller: p.ID, sources: memo}
				want := gatherSources(g, p.ID, excluded, plain, false)
				got := gatherSourcesInto(buf, g, p.ID, excluded, via, false)
				if !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
					t.Fatalf("round %d, excluded %v: into a buffer %+v, want %+v", round, excluded, got, want)
				}
				if len(got) > 0 && cap(buf) >= len(got) && &got[0] != &buf[:1][0] {
					t.Errorf("round %d, excluded %v: a buffer of cap %d was not reused for %d candidates", round, excluded, cap(buf), len(got))
				}
				// Scribble on the candidates, as a plan's sort and stamps do:
				// the memo's entry must not see it.
				for i := range got {
					got[i].Doomed, got[i].Keep = true, 7
				}
				sortTapSources(got)
				if len(got) > 0 {
					buf = got[:0]
				}

				for _, s := range costs {
					cost, err := ParseCost(s)
					if err != nil {
						t.Fatal(err)
					}
					wantPlan, wantOK, wantSp := g.autoTapWishedDearLocked(p.ID, cost, 0, excluded, &autoTapWish{g: g, controller: p.ID})
					gotPlan, gotOK, gotSp := g.autoTapWishedDearLocked(p.ID, cost, 0, excluded, &autoTapWish{g: g, controller: p.ID, sources: memo})
					if gotOK != wantOK || !reflect.DeepEqual(gotPlan, wantPlan) || gotSp != wantSp {
						t.Errorf("round %d, excluded %v, %s: through the memo %v %+v %+v, want %v %+v %+v",
							round, excluded, s, gotOK, gotPlan, gotSp, wantOK, wantPlan, wantSp)
					}
				}
			}
		}
	})
}
