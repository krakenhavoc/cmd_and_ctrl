package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// s82_old_f242_test.go — GAP7 batch f242 (#6479), through the real catalog.

const f242DiluHorse = "d8fb309d-e3c9-4d51-8596-baae80b130a1"

func TestF242DiluHorseIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(f242DiluHorse)
	if !ok || spec.Name != "The Dilu Horse" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered %v as %q (%v, caveats %v)", ok, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF242DiluHorseGivesHorsemanshipToYourCommandersOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SqActive(g)
	effectstest.AdvanceToMain(t, g)
	mine := effectstest.DcSeed(g, me.ID, "My Commander", "Legendary Creature — Human", "", 2, 2)
	theirs := effectstest.DcSeed(g, opp.ID, "Their Commander", "Legendary Creature — Human", "", 2, 2)
	plain := effectstest.DcSeed(g, me.ID, "Plain Bear", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			switch g.Battlefield.Cards[i].InstanceID {
			case mine, theirs:
				g.Battlefield.Cards[i].IsCommander = true
			}
		}
	})
	effectstest.PushCatalogPermanent(g, me.ID, "The Dilu Horse", "Legendary Creature — Horse", f242DiluHorse, false)
	g.BumpLayerVersionForTest()
	if !effectstest.EffectiveAbilitiesContain(t, g, mine, "horsemanship") {
		t.Error("my commander lacks horsemanship")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, theirs, "horsemanship") {
		t.Error("an opponent's commander gained horsemanship")
	}
	if effectstest.EffectiveAbilitiesContain(t, g, plain, "horsemanship") {
		t.Error("a non-commander gained horsemanship")
	}
}
