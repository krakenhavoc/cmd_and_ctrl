package game

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// CR 901.12d: at a Two-Headed Giant table each teammate may roll the planar
// die, and each player's cost counts that player's own rolls this turn.
func TestEachTeammatePaysForTheirOwnPlanarDieRolls(t *testing.T) {
	installPlanes(t, testPlanes(40))
	g := newTwoHeadedGiantLobby(t, 4)
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Planechase: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(21, 3))); err != nil {
		t.Fatal(err)
	}
	keepAllPlanechase(t, g)
	advanceIntoStep(t, g, StepPrecombatMain)
	first, second := g.Seats[g.Turn.ActiveSeat], g.Seats[g.Turn.ActiveSeat+1]

	costs := func(g *Game, wantFirst, wantSecond string) {
		t.Helper()
		g.WithWriteLock(func() {
			for i, p := range []uuid.UUID{first.ID, second.ID} {
				got, ok := g.PlanarDieCostForEffect(p)
				if want := []string{wantFirst, wantSecond}[i]; !ok || got.String() != want && !(want == "{0}" && got.String() == "") {
					t.Errorf("teammate %d pays %q, want %s", i+1, got.String(), want)
				}
			}
		})
	}
	roll := func(p *Player) {
		t.Helper()
		g.WithWriteLock(func() {
			g.PendingTriggers = nil
			g.Turn.PriorityHolder = p.Seat
		})
		for len(g.StackMeta) > 0 {
			resolveTop(t, g)
		}
		g.WithWriteLock(func() { g.Turn.PriorityHolder = p.Seat })
		if err := rollPlanarDie(g, p); err != nil {
			t.Fatalf("%s rolls: %v", p.Name, err)
		}
	}
	costs(g, "{0}", "{0}")
	roll(first)
	costs(g, "{1}", "{0}")
	roll(first)
	costs(g, "{2}", "{0}")
	roll(second)
	costs(g, "{2}", "{1}")

	// A restore point keeps the two counts apart.
	raw, err := json.Marshal(snapshotPlanechase(g, &ContinuationCensus{}))
	if err != nil {
		t.Fatal(err)
	}
	var snap planechaseSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	live := g.Planechase
	snap.restoreInto(g)
	costs(g, "{2}", "{1}")
	// And so does an undo's clone.
	g.Planechase = clonePlanechase(live)
	costs(g, "{2}", "{1}")
}
