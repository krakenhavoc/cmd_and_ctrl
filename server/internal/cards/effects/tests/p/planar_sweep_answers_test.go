package testsp

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// planar_sweep_answers_test.go is #8082: a plane's sweep declared on the
// card's Spec.Purpose and not on the triggered row that does it matched no
// held answer, because smart auto-pass reads an ability's sweep from its
// row (StackItem.AbilityPurpose). So an opponent's Astral Arena chaos
// trigger, 2 damage to each creature, left Selfless Spirit answers_now
// false, and smart auto-pass passed the window the 2/2 died in.

const oracleSelflessSpirit8082 = "71d785a9-ddc8-472e-a778-a551b444a4bd"

// spiritVerdictUnderChaos rolls chaos for the active player with plane
// face up, passes once so the next seat holds priority over the chaos
// trigger, and returns that seat's Selfless Spirit verdict.
func spiritVerdictUnderChaos(t *testing.T, plane effectstest.PlaneFixture) *bool {
	t.Helper()
	return spiritVerdictUnder(t, plane, func(g *game.Game, _ game.Card, roller uuid.UUID) { rollChaos(t, g, roller) })
}

// spiritVerdictUnder is spiritVerdictUnderChaos with what puts the
// plane's trigger on the stack given by fire.
func spiritVerdictUnder(t *testing.T, plane effectstest.PlaneFixture, fire func(g *game.Game, plane game.Card, roller uuid.UUID)) *bool {
	t.Helper()
	g, card := effectstest.NewPlaneGame(t, plane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	spirit := effectstest.PushCatalogPermanent(g, opp.ID, "Selfless Spirit", "Creature — Spirit", oracleSelflessSpirit8082, false)
	fire(g, card, me.ID)
	if len(g.StackMeta) != 1 {
		t.Fatalf("%d items on the stack, want the plane's trigger", len(g.StackMeta))
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if g.Seats[g.Turn.PriorityHolder].ID != opp.ID {
		t.Fatalf("priority is with seat %d, want %s", g.Turn.PriorityHolder, opp.Name)
	}
	for _, m := range legal.EnumerateFor(g, opp.ID) {
		if m.Source == spirit && m.Kind == legal.KindActivate {
			return m.AnswersNow
		}
	}
	t.Fatal("Selfless Spirit's sacrifice is not offered")
	return nil
}

func TestSelflessSpiritAnswersAnOpponentsAstralArenaChaos(t *testing.T) {
	v := spiritVerdictUnderChaos(t, PlaneAstralArena)
	if v == nil || !*v {
		t.Errorf("Selfless Spirit under Astral Arena's 2 damage to each creature: answers_now %v, want true", v)
	}
}

// Mount Keralia's planeswalk-away damage is counted from its pressure
// counters (game.SweepCountCountersOnSource).
func TestSelflessSpiritAnswersMountKeraliasEruption(t *testing.T) {
	v := spiritVerdictUnder(t, PlaneMountKeralia, func(g *game.Game, plane game.Card, roller uuid.UUID) {
		g.WithWriteLock(func() {
			g.PutCountersOnFaceUpPlanarCardForEffect(plane.InstanceID, "pressure", 3)
			_ = g.PlaneswalkForEffect(roller)
		})
		g.RunStateChecksForTest()
	})
	if v == nil || !*v {
		t.Errorf("Selfless Spirit under Mount Keralia's damage to each creature: answers_now %v, want true", v)
	}
}

// Indestructible saves nothing from an exile (#7704): Grand Ossuary's
// chaos exiles every creature, so the Spirit is no answer to it.
func TestSelflessSpiritDoesNotAnswerGrandOssuarysExile(t *testing.T) {
	v := spiritVerdictUnderChaos(t, PlaneGrandOssuary)
	if v != nil && *v {
		t.Error("Selfless Spirit under Grand Ossuary's exile of all creatures: answers_now true, want false")
	}
}

// TestPlanarSweepsAreDeclaredOnTheirRows guards #8082: a planar card that
// declares a sweep on its Spec.Purpose declares one on a triggered row too,
// the row that does it.
func TestPlanarSweepsAreDeclaredOnTheirRows(t *testing.T) {
	data, err := os.ReadFile("../../../coverage/planar_cards.txt")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "\t")
		if _, err := uuid.Parse(f[0]); err != nil || len(f) < 2 {
			continue
		}
		d := effects.LookupDef(f[0])
		if d == nil || d.Purpose == nil || d.Purpose.Sweep.IsZero() {
			continue
		}
		checked++
		rowSweep := false
		for _, tr := range d.Triggered {
			rowSweep = rowSweep || !tr.Purpose.Sweep.IsZero()
		}
		if !rowSweep {
			t.Errorf("%s declares a sweep on the card but on none of its triggered rows", f[1])
		}
	}
	if checked < 12 {
		t.Errorf("checked %d planar cards with a sweep, want at least 12", checked)
	}
}
