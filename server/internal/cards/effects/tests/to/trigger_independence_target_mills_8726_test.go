package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_target_mills_8726_test.go — the follow-up trig182
// left on #8726: effects.TargetPlayerMills(n) and TargetPlayerMillsTwo were
// closures, so every triggered row built on them answered "The game can't
// yet compare X's trigger with the others". Both are Do(TargetPlayerMillsStep)
// now and declare game.FootprintTargetPlayerMills.

// millsTable is a four-seat catalog game, every seat on "when it matters",
// each library ten cards deep. libs counts the cards left in all of them.
func millsTable(t *testing.T) (*game.Game, *game.Player, func() int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		for i := 0; i < 10; i++ {
			p.Library.PushTop(game.NewCard("Island", p.ID))
		}
	}
	libs := func() int {
		n := 0
		for _, p := range g.Seats {
			n += p.Library.Size()
		}
		return n
	}
	return g, g.Seats[0], libs
}

// An enters mill beside Soul Warden's gain: the mill touches a library and
// a graveyard, the gain a life total, so neither order changes anything.
func TestEntersTargetPlayerMillsBesideSoulWardenDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		name string
		n    int
	}{
		{"Wall of Lost Thoughts", 4},
		{"Homarid Explorer", 4},
		{"Returned Centaur", 4},
		{"Reito Sentinel", 3},
		{"Nimana Skydancer", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, libs := millsTable(t)
			effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.OracleByName("Soul Warden"), false)
			life, before := me.Life, libs()
			o := effectstest.OracleByName(tc.name)
			if o == "" {
				t.Fatalf("no catalog row for %s", tc.name)
			}
			effectstest.EnterFromHand(t, g, me.ID, tc.name, "Creature", o)
			if ch := settle8833(t, g); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			if got := before - libs(); got != tc.n {
				t.Errorf("%d cards milled, want %d", got, tc.n)
			}
			if me.Life != life+1 {
				t.Errorf("life %d, want %d", me.Life, life+1)
			}
		})
	}
}

// Extractor Demon's "whenever another creature leaves the battlefield, you
// may have target player mill two cards" beside Blood Artist's drain, as a
// Bear dies: no prompt, and the mill happens.
func TestExtractorDemonBesideBloodArtistDoesNotAsk(t *testing.T) {
	g, me, libs := millsTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Extractor Demon", "Creature — Demon", effectstest.OracleByName("Extractor Demon"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", effectstest.OracleByName("Blood Artist"), false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	before := libs()
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	if ch := settle8833(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if got := before - libs(); got != 2 {
		t.Errorf("%d cards milled, want 2", got)
	}
}
