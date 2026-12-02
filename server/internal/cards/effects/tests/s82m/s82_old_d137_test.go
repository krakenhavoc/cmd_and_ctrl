package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

const oldD137RinSeriOracle = "db906e6b-b006-4035-b799-721d5921cfee"

func TestOldD137RinAndSeriIsRegisteredFull(t *testing.T) {
	def, ok := effects.Lookup(oldD137RinSeriOracle)
	if !ok || def.Name != "Rin and Seri, Inseparabler" || def.Completeness != effects.CompletenessFull || len(def.Caveats) != 0 {
		t.Fatalf("Rin and Seri: %+v ok=%v", def, ok)
	}
}

func TestOldD137RinAndSeriSwapsCatsAndDogsAndGivesHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Rin and Seri, Inseparabler", "Legendary Creature — Dog Cat Scientist", oldD137RinSeriOracle, 3, 2)
	cat := effectstest.B12Creature(g, me.ID, "Kitty", "Creature — Cat", 1, 1)
	dog := effectstest.B12Creature(g, me.ID, "Doggo", "Creature — Dog", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Cat", "Creature — Cat", 1, 1)
	for name, id := range map[string]uuid.UUID{"cat": cat, "dog": dog} {
		s := effectstest.EffectiveSubtypes(t, g, id)
		if !effects.HasFold(s, "Dog") || !effects.HasFold(s, "Cat") {
			t.Errorf("my %s is %v, want Cat and Dog", name, s)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, id, "haste") {
			t.Errorf("my %s has no haste", name)
		}
	}
	if s := effectstest.EffectiveSubtypes(t, g, bear); effects.HasFold(s, "Dog") || effects.HasFold(s, "Cat") {
		t.Errorf("my Bear is %v, want unchanged", s)
	}
	if effectstest.HasKeywordOnBattlefield(t, g, bear, "haste") {
		t.Error("my Bear has haste")
	}
	if s := effectstest.EffectiveSubtypes(t, g, theirs); effects.HasFold(s, "Dog") {
		t.Errorf("an opponent's Cat became a Dog: %v", s)
	}
	if effectstest.HasKeywordOnBattlefield(t, g, theirs, "haste") {
		t.Error("an opponent's Cat has haste")
	}
}
