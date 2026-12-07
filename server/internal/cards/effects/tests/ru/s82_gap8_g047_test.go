package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g047_test.go — S82 GAP8 batch g047, seam S8-29 (#6479): the
// counter one-offs. Each test plays the real catalog entry.

const (
	g047ArmorerOracle = "f7ca30e2-2414-4118-b253-89312cdb49e1"
	g047SquenOracle   = "2fa6a0b2-de61-4eba-9ace-01b6ea2de802"
	g047RatOracle     = "122cecff-4503-4f3f-a242-9078ebcd913f"
)

func TestG047CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		g047ArmorerOracle: "Cloudsculpt Armorer", g047SquenOracle: "Uh, Squen & Cragg Made a Card", g047RatOracle: "Impressive Rat",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q, %s, caveats %v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// g047SeedLibrary empties p's library and puts one nonland card in it, so
// a seek for a nonland card has exactly one answer.
func g047SeedLibrary(g *game.Game, p *game.Player) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Library.Cards = nil
		p.Library.PushTop(game.Card{InstanceID: id, Name: "Library Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
			Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
		p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
	})
	return id
}

func g047Counter(t *testing.T, g *game.Game, id uuid.UUID, kind string, delta int) {
	t.Helper()
	var err error
	g.WithWriteLock(func() { err = g.AddCounterForEffect(id, kind, delta) })
	if err != nil {
		t.Fatalf("AddCounterForEffect: %v", err)
	}
	g.RunStateChecksForTest()
}

func TestG047CloudsculptArmorerSeeksWhenCountersAreRemovedFromYourPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B27Push(g, me.ID, "Cloudsculpt Armorer", "Creature — Jellyfish Artificer", g047ArmorerOracle, "{3}{U}", 3, 3, "U")
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	seek := g047SeedLibrary(g, me)

	g047Counter(t, g, bear, game.CounterPlusOne, 2)
	g047Counter(t, g, theirs, game.CounterPlusOne, 1)
	g047Counter(t, g, theirs, game.CounterPlusOne, -1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B12ZoneOf(g, seek) != game.ZoneLibrary {
		t.Fatal("placing counters, or removing one from an opponent's permanent, sought a card")
	}
	g047Counter(t, g, bear, game.CounterPlusOne, -1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B12ZoneOf(g, seek) != game.ZoneHand {
		t.Fatalf("the nonland card is in %s after a counter came off my Bear, want my hand", effectstest.B12ZoneOf(g, seek))
	}
}

func TestG047CloudsculptArmorerEntersAndShieldsATarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.CastRingCreature(t, g, "Cloudsculpt Armorer", "Creature — Jellyfish Artificer", g047ArmorerOracle, 3, 3)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LayeredCard(t, g, bear).Counters[game.CounterShield]; got != 1 {
		t.Fatalf("the target has %d shield counters, want 1", got)
	}
}

func TestG047UhSquenReversesPlusAndMinusCountersOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	plus := effectstest.B12Creature(g, me.ID, "Plus Bear", "Creature — Bear", 3, 3)
	minus := effectstest.B12Creature(g, me.ID, "Minus Bear", "Creature — Bear", 3, 3)
	g047Counter(t, g, plus, game.CounterPlusOne, 1)
	g047Counter(t, g, minus, game.CounterMinusOne, 2)
	effectstest.B27Push(g, me.ID, "Uh, Squen & Cragg Made a Card", "Enchantment", g047SquenOracle, "{1}{B/G}", 0, 0, "B", "G")
	g.BumpLayerVersionForTest()
	pt := func(id uuid.UUID) (int, int) {
		c := effectstest.LayeredCard(t, g, id)
		return c.CurrentPower(), c.CurrentToughness()
	}
	if p, tough := pt(plus); p != 2 || tough != 2 {
		t.Errorf("a 3/3 with a +1/+1 counter is %d/%d, want 2/2", p, tough)
	}
	if p, tough := pt(minus); p != 5 || tough != 5 {
		t.Errorf("a 3/3 with two -1/-1 counters is %d/%d, want 5/5", p, tough)
	}
	if c := effectstest.LayeredCard(t, g, plus); c.Counters[game.CounterPlusOne] != 1 {
		t.Error("the counter is still a +1/+1 counter")
	}
	second := effectstest.B27Push(g, me.ID, "Uh, Squen & Cragg Made a Card", "Enchantment", g047SquenOracle, "{1}{B/G}", 0, 0, "B", "G")
	g.BumpLayerVersionForTest()
	if p, _ := pt(plus); p != 2 {
		t.Errorf("with two copies the +1/+1 Bear is %d power, want 2: the reversal is not cumulative", p)
	}
	effectstest.KillCreature(t, g, me.ID, second)
	g.BumpLayerVersionForTest()
	if p, _ := pt(plus); p != 2 {
		t.Errorf("with one copy left the +1/+1 Bear is %d power, want 2", p)
	}
}

func TestG047ImpressiveRatHoleCounterInvestigatesEachTimeThatLandTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rat := effectstest.B27Push(g, me.ID, "Impressive Rat", "Creature — Rat", g047RatOracle, "{2}{B}", 3, 2, "B")
	land := effectstest.PushLand(g, opp.ID, "Their Island")
	other := effectstest.PushLand(g, opp.ID, "Their Other Island")
	mine := effectstest.PushLand(g, me.ID, "My Island")
	effectstest.KillCreature(t, g, me.ID, rat)
	g.RunStateChecksForTest()
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(mine)); err == nil {
		t.Fatal("a land you control is not a legal target")
	}
	effectstest.PickCard(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LayeredCard(t, g, land).Counters["hole"]; got != 1 {
		t.Fatalf("the land has %d hole counters, want 1", got)
	}
	clues := func() int { return effectstest.TmtB1Count(g, me.ID, "Clue") }
	tap := func(id uuid.UUID) {
		g.WithWriteLock(func() { _ = g.TapTargetForEffect(id) })
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
	}
	tap(other)
	if n := clues(); n != 0 {
		t.Fatalf("another land tapping made %d Clues", n)
	}
	tap(land)
	if n := clues(); n != 1 {
		t.Fatalf("%d Clues after the land tapped, want 1 for the Rat's controller", n)
	}
	g.WithWriteLock(func() { _ = g.UntapTargetForEffect(land) })
	g047Counter(t, g, land, "hole", -1)
	tap(land)
	if n := clues(); n != 2 {
		t.Fatalf("%d Clues after it tapped again with no hole counter, want 2: the watch is the land's, not the counter's", n)
	}
}
