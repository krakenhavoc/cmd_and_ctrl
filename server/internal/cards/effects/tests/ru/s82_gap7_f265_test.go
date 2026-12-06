package testsru

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const gap7F265Spirit = "408daaa3-29c6-4a98-8e7c-19b97ecf606c"

func TestGap7F265EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{gap7F265Spirit: "Spirit of the Season"} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// gap7F265Cast casts the Spirit on the given date and settles its trigger.
func gap7F265Cast(t *testing.T, g *game.Game, on time.Time) uuid.UUID {
	t.Helper()
	defer game.SetWallClockNowForTest(func() time.Time { return on })()
	// CastHoldCreature passes priority once: the spell resolves and the trigger resolves from it.
	id := effectstest.CastHoldCreature(t, g, "Spirit of the Season", "Creature — Treefolk Spirit", gap7F265Spirit, 3, 3)
	for i := 0; i < 3 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	return id
}

func TestGap7F265SpiritInSummerGainsHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	life := me.Life
	id := gap7F265Cast(t, g, time.Date(2027, time.July, 4, 12, 0, 0, 0, time.UTC))
	g.BumpLayerVersionForTest()
	if !effectstest.HasKeywordOf(g, id, "haste") {
		t.Error("the Spirit has no haste in summer")
	}
	if n := effectstest.CountersOf(t, g, id); n != 0 {
		t.Errorf("%d +1/+1 counters in summer, want 0", n)
	}
	if me.Life != life {
		t.Errorf("life %d, want %d", me.Life, life)
	}
}

func TestGap7F265SpiritInAutumnGetsACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := gap7F265Cast(t, g, time.Date(2027, time.October, 4, 12, 0, 0, 0, time.UTC))
	if n := effectstest.CountersOf(t, g, id); n != 1 {
		t.Errorf("%d +1/+1 counters in autumn, want 1", n)
	}
	g.BumpLayerVersionForTest()
	if effectstest.HasKeywordOf(g, id, "haste") {
		t.Error("haste in autumn")
	}
}

func TestGap7F265SpiritInWinterGainsFiveLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	life := me.Life
	id := gap7F265Cast(t, g, time.Date(2027, time.January, 4, 12, 0, 0, 0, time.UTC))
	if me.Life != life+5 {
		t.Errorf("life %d, want %d", me.Life, life+5)
	}
	if n := effectstest.CountersOf(t, g, id); n != 0 {
		t.Errorf("%d +1/+1 counters in winter, want 0", n)
	}
}

func TestGap7F265SpiritInSpringSearchesForABasicLandAndShuffles(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedSearchLibrary(me,
		effectstest.SearchTestLand("Forest", "Basic Land — Forest"),
		effectstest.SearchTestLand("Temple Garden", "Land — Forest Plains"),
		game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	defer game.SetWallClockNowForTest(func() time.Time { return time.Date(2027, time.April, 4, 12, 0, 0, 0, time.UTC) })()
	effectstest.CastHoldCreature(t, g, "Spirit of the Season", "Creature — Treefolk Spirit", gap7F265Spirit, 3, 3)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt in spring")
	}
	for _, bad := range []string{"Temple Garden", "Bear"} {
		if effectstest.SearchOptionNamed(g, c, bad) != uuid.Nil {
			t.Errorf("the search offered %s, which is not a basic land card", bad)
		}
	}
	hand := me.Hand.Size()
	effectstest.AnswerSearchNamed(t, g, me.ID, "Forest")
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d -> %d, want +1", hand, me.Hand.Size())
	}
}
