package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_library_payoffs_8726_test.go — #8726's library,
// hand and graveyard group: Norn's Wellspring's "scry 1 and put an oil
// counter on this artifact" wrapped its scry in a closure, so beside Blood
// Artist the batch asked "The game can't yet compare Norn's Wellspring's
// trigger with the others". Its steps are Scry and CounterOnThis now.
// Selhoff Occultist's "target player mills a card" was a closure too; it is
// TargetPlayerMillsStep (game.FootprintTargetPlayerMills) now.

// wellspringDeath puts Norn's Wellspring, the named catalog cards and a Bear
// on my side, every seat on "when it matters", destroys the Bear and plays
// the batch out. It returns the first order prompt, and the oil counters.
func wellspringDeath(t *testing.T, beside ...string) (asked *game.PendingChoice, oil int) {
	t.Helper()
	asked, oil, _ = deathBatch8726(t, "Norn's Wellspring", beside...)
	return asked, oil
}

// deathBatch8726 is wellspringDeath for any first card, and also returns how
// many cards left the two players' libraries.
func deathBatch8726(t *testing.T, first string, beside ...string) (asked *game.PendingChoice, oil, milled int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for i := 0; i < 5; i++ {
		me.Library.PushTop(game.NewCard("Island", me.ID))
	}
	opp := g.Seats[1]
	for i := 0; i < 5; i++ {
		opp.Library.PushTop(game.NewCard("Island", opp.ID))
	}
	libs := func() int { return me.Library.Size() + opp.Library.Size() }
	before := libs()
	well := effectstest.PushCatalogPermanent(g, me.ID, first, "Artifact", effectstest.OracleByName(first), false)
	for _, n := range beside {
		o := effectstest.OracleByName(n)
		if o == "" {
			t.Fatalf("no catalog row for %s", n)
		}
		effectstest.PushCatalogPermanent(g, me.ID, n, "Creature — Vampire", o, false)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	asked = settle8833(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, well); c != nil {
		oil = c.Counters["oil"]
	}
	return asked, oil, before - libs()
}

// Blood Artist's drain and the Wellspring's scry and counter touch nothing
// the other reads, so no order shows.
func TestNornsWellspringBesideBloodArtistDoesNotAsk(t *testing.T) {
	asked, oil := wellspringDeath(t, "Blood Artist")
	if asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if oil != 1 {
		t.Errorf("%d oil counters, want 1", oil)
	}
}

// Beside Fecundity's "you may draw" it still asks, now for a real reason:
// the scry changes which card that draw would take, and is seen first.
func TestNornsWellspringBesideAMayDrawStillAsks(t *testing.T) {
	asked, _ := wellspringDeath(t, "Fecundity")
	if asked == nil {
		t.Fatal("didn't ask: the scry decides which card Fecundity's draw takes")
	}
	if strings.Contains(asked.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want a reason, not an undescribed trigger", asked.TriggerOrderWhy)
	}
}

// Selhoff Occultist's mill and Blood Artist's drain: a library and a life
// total, so no order shows.
func TestSelhoffOccultistBesideBloodArtistDoesNotAsk(t *testing.T) {
	asked, _, milled := deathBatch8726(t, "Selhoff Occultist", "Blood Artist")
	if asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if milled != 1 {
		t.Errorf("%d cards milled, want 1", milled)
	}
}

// Beside Fecundity's "you may draw" it still asks: the milled card is seen
// before that "you may" is decided.
func TestSelhoffOccultistBesideAMayDrawStillAsks(t *testing.T) {
	asked, _, _ := deathBatch8726(t, "Selhoff Occultist", "Fecundity")
	if asked == nil {
		t.Fatal("didn't ask: the mill shows a card before Fecundity's \"you may\"")
	}
	if strings.Contains(asked.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want a reason, not an undescribed trigger", asked.TriggerOrderWhy)
	}
}
