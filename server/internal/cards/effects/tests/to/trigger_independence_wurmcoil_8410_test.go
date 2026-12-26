package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_wurmcoil_8410_test.go — #8410: Wurmcoil Engine's
// dies row was a closure applying two CreateToken steps, so it declared
// no footprint and every batch it was in asked. It is an effects.Do of
// the same two steps now, and the registry derives its footprint.

func TestWurmcoilEnginesDeathDeclaresBothWurms(t *testing.T) {
	o := effectstest.OracleByName("Wurmcoil Engine")
	if o == "" {
		t.Fatal("no catalog row for Wurmcoil Engine")
	}
	var keywords []string
	for _, r := range game.CatalogTriggers(o) {
		for _, s := range r.Footprint {
			if s.Kind == game.FootprintCreateToken && s.N == 1 && len(s.TokenKeywords) == 1 {
				keywords = append(keywords, s.TokenKeywords[0])
			}
		}
	}
	if len(keywords) != 2 || keywords[0] != "deathtouch" || keywords[1] != "lifelink" {
		t.Errorf("token steps with keywords %v, want [deathtouch lifelink]", keywords)
	}
}

// The issue's board: Wrath of God over Wurmcoil Engine and Blood Artist.
// The Wurms and the drains can't change one another: no prompt, and one
// deathtouch Wurm and one lifelink Wurm.
func TestAWipeOverWurmcoilAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Wurmcoil Engine", "Artifact Creature — Phyrexian Wurm")
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	if ch := wrath(t, g); ch != nil {
		t.Fatalf("an order prompt: %q", ch.TriggerOrderWhy)
	}
	wurms := effectstest.BattlefieldIDsNamed(g, "Phyrexian Wurm")
	if len(wurms) != 2 {
		t.Fatalf("%d Phyrexian Wurms, want 2", len(wurms))
	}
	dt, ll := 0, 0
	for _, id := range wurms {
		if effectstest.HasEffectiveKeyword(t, g, id, "deathtouch") {
			dt++
		}
		if effectstest.HasEffectiveKeyword(t, g, id, "lifelink") {
			ll++
		}
	}
	if dt != 1 || ll != 1 {
		t.Errorf("%d deathtouch and %d lifelink Wurms, want 1 and 1", dt, ll)
	}
}

// Under Cathars' Crusade, which watches the Wurms entering, it still asks.
func TestAWipeOverWurmcoilUnderCatharsCrusadeStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Wurmcoil Engine", "Artifact Creature — Phyrexian Wurm")
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle, false)
	if ch := wrath(t, g); ch == nil {
		t.Error("a wipe over Wurmcoil Engine and Blood Artist under Cathars' Crusade did not ask")
	}
}
