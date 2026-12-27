package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 702.145c, d and f hold "any time", not only as something enters or
// leaves (ADR 0132, amendment 2026-12-27).

// Night falls while Darksteel Mutation has taken a werewolf's daybound. The
// Aura is destroyed, daybound is back, and it turns over at once.
func TestAWerewolfThatGetsDayboundBackAtNightTurnsOver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[0]
	id := effectstest.ImportAndCast(t, g, effectstest.FearfulVillagerRow(), p)
	effectstest.MonSettle(t, g)
	aura := effectstest.CastCatalogSpell(t, g, "Darksteel Mutation", "Enchantment — Aura", "05a4f8ff-49da-42af-add5-6248c4b0644b", dayboundTarget(id))
	effectstest.MonSettle(t, g)
	g.WithWriteLock(func() { g.BecomeNightForEffect() })
	if c, _ := effectstest.BattlefieldCard(g, id); c.ActiveFace != 0 {
		t.Fatalf("a creature without daybound turned over (face %d)", c.ActiveFace)
	}
	effectstest.CastCatalogSpell(t, g, "Disenchant", "Instant", "a7e97fa9-4b72-4548-b854-5be5f18a6f1a", dayboundTarget(aura))
	effectstest.MonSettle(t, g)
	if effectstest.OnBattlefieldByID(g, aura) {
		t.Fatal("Disenchant left Darksteel Mutation in play")
	}
	if c, _ := effectstest.BattlefieldCard(g, id); c.Name != "Fearsome Werewolf" {
		t.Errorf("with daybound back at night it is %q, want Fearsome Werewolf", c.Name)
	}
}

// The Weekly Princess leaves and it stops being day or night. A daybound
// werewolf is still there, so it becomes day again straight away.
func TestADayboundPermanentRestartsTheDayTheWeeklyPrincessEnded(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	p := g.Seats[0]
	princess := effectstest.PushCatalogPermanent(g, p.ID, "The Weekly Princess", "Legendary Creature — Human Noble", "3088d1ba-a478-4657-8675-195fc4f7d23c", false)
	effectstest.ImportAndCast(t, g, effectstest.FearfulVillagerRow(), p)
	effectstest.MonSettle(t, g)
	effectstest.CastCatalogSpell(t, g, "Murder", "Instant", "938b4e2c-88d9-4637-bc00-e228920c9a78", dayboundTarget(princess))
	effectstest.MonSettle(t, g)
	if effectstest.OnBattlefieldByID(g, princess) {
		t.Fatal("Murder left the Princess in play")
	}
	if got := effectstest.DnDesignation(g); got != game.DesignationDay {
		t.Errorf("designation = %q, want day: a daybound permanent is on the battlefield", got)
	}
}
