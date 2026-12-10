package testso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// opponent_mode_seam8_08_test.go — seam S8-08 (#6479): "Target opponent
// chooses one —" (Truth or Dare). The caster names the opponent, who must
// be a legal target; that opponent chooses the bullet (CR 700.2e); the
// caster then targets them (CR 601.2c).

const omTruthOrDare = "0deeaca6-730a-425a-a117-875c928c9913"

func TestTruthOrDareIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(omTruthOrDare)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Truth or Dare: registered %v, %+v", ok, spec.Completeness)
	}
}

// omStartTruthOrDare casts Truth or Dare from seat 0, names seat 1, and
// has seat 1 choose `mode`; the caster then targets seat 1.
func omStartTruthOrDare(t *testing.T, mode int) (g *game.Game, spell uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, a, b := g.Seats[0], g.Seats[1], g.Seats[2]
	spell, err := omCast(t, g, "Truth or Dare", omTruthOrDare, game.CastSpellParams{})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	if len(g.StackMeta) != 0 {
		t.Fatal("the spell reached the stack before its mode was chosen")
	}
	effectstest.OtChooseOpponent(t, g, me.ID, a.ID)
	if omModePick(g, a.ID) == nil {
		t.Fatal("the named opponent was not asked for the mode")
	}
	omChoose(t, g, a.ID, mode)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("the caster was not asked to target the opponent")
	}
	if slices.Contains(p.PickTargetPlayers, b.ID) || slices.Contains(p.PickTargetPlayers, me.ID) {
		t.Fatalf("the target offer %v names someone other than the opponent who chose", p.PickTargetPlayers)
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{effectstest.OtPlayer(b.ID)}); err == nil {
		t.Fatal("another opponent was accepted as the target")
	}
	effectstest.OtAnswer(t, g, me.ID, effectstest.OtPlayer(a.ID))
	item := effectstest.OtItemFrom(g, spell)
	if item == nil || item.ModeChooser != a.ID || len(item.Targets) != 1 || item.Targets[0].ID != a.ID {
		t.Fatalf("the spell's item = %+v, want it targeting %s, who chose", item, a.Name)
	}
	return g, spell
}

func TestTruthOrDareTruthRevealsThatPlayersHandForTheRestOfTheGame(t *testing.T) {
	g, _ := omStartTruthOrDare(t, 0)
	a, b := g.Seats[1], g.Seats[2]
	effectstest.PassPriorityAroundTable(t, g)
	var revealed, other []string
	g.WithWriteLock(func() { revealed, other = g.HandRevealedLocked(a.ID), g.HandRevealedLocked(b.ID) })
	if len(revealed) == 0 || len(other) != 0 {
		t.Fatalf("revealed %v for the target and %v for another opponent", revealed, other)
	}
	effectstest.ToNextUpkeep(t, g)
	effectstest.ToNextUpkeep(t, g)
	g.WithWriteLock(func() { revealed = g.HandRevealedLocked(a.ID) })
	if len(revealed) == 0 {
		t.Error("the hand stopped being revealed after the turn")
	}
}

func TestTruthOrDareDareMillsAllButTheBottomTen(t *testing.T) {
	g, _ := omStartTruthOrDare(t, 1)
	a := g.Seats[1]
	var bottom []uuid.UUID
	g.WithWriteLock(func() {
		for a.Library.Size() < 25 {
			effectstest.PushLibraryCardForTest(a, game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: a.ID, Controller: a.ID})
		}
		for _, c := range a.Library.Cards[:10] {
			bottom = append(bottom, c.InstanceID)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if a.Library.Size() != 10 {
		t.Fatalf("library %d, want 10", a.Library.Size())
	}
	for _, id := range bottom {
		if !a.Library.Contains(id) {
			t.Fatal("a card of the bottom ten was milled")
		}
	}
}

func TestTruthOrDareCantNameAnOpponentWithHexproof(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, a, b, c := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	g.WithWriteLock(func() { b.Statics = append(b.Statics, game.PlayerStatic{Keyword: game.KeywordHexproof}) })
	if _, err := omCast(t, g, "Truth or Dare", omTruthOrDare, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	got := effectstest.OtOfferedSeats(effectstest.OtOptionPick(t, g, me.ID))
	if slices.Contains(got, b.ID) || !slices.Contains(got, a.ID) || !slices.Contains(got, c.ID) {
		t.Fatalf("offered %v: the hexproof opponent must not be, the others must", got)
	}
}
