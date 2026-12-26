package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_fixed_pt_8540_test.go — #8540: a P/T static that
// a batch can't change is not a reason to ask. Skullclamp's fixed +1/-1
// (StaticAbility.FixedPT) can't be changed by a +1/+1 counter, and Sword
// of the Squeak's count (StaticAbility.ReadsCreaturesOnly) can't be
// changed by a tax's payment or draw.

const (
	devilishValetOracle  = "e1e0dc37-20c9-4236-ae01-e0891ce83afb"
	skullclampOracle     = "65986c1b-8e51-4604-b685-d82fa7d1263a"
	catharsCrusadeOracle = "cc65ac73-5bef-4ecb-ad8e-39199084c027"
)

// valetBoard is Nesting Dovehawk and Devilish Valet under me, plus a
// Bear, and the static the case adds. It returns Valet, the Bear and the
// static's source.
func valetBoard(t *testing.T, g *game.Game, me *game.Player, name, typeLine, oracle string) (valet, bear, static uuid.UUID) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Nesting Dovehawk", "Creature — Bird", nestingDovehawkOracle, false)
	valet = effectstest.PushCatalogPermanent(g, me.ID, "Devilish Valet", "Creature — Devil", devilishValetOracle, false)
	bear = effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	if name != "" {
		static = effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
	}
	return valet, bear, static
}

// soldierEnters makes a creature token under p: Dovehawk's counter and
// Valet's doubling trigger together.
func soldierEnters(t *testing.T, g *game.Game, p uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(p, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, 1); err != nil {
			t.Fatal(err)
		}
	})
}

// The issue's repro (8080102 t11): Dovehawk's counter beside Valet's
// doubling, with Skullclamp on a Bear or on nothing. The counter can't
// change Skullclamp's +1/-1. (On Valet or Dovehawk, its "whenever
// equipped creature dies" keeps track of the creature, which still asks
// for a reason of its own.)
func TestSkullclampDoesNotMakeDovehawkBesideValetAsk(t *testing.T) {
	for _, host := range []string{"Bear", ""} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		_, bear, clamp := valetBoard(t, g, me, "Skullclamp", "Artifact — Equipment", skullclampOracle)
		if host == "Bear" {
			effectstest.AttachForTest(t, g, clamp, bear)
		}
		soldierEnters(t, g, me.ID)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("Skullclamp on %q: asked for an order: %q", host, ch.TriggerOrderWhy)
		}
	}
}

// What still asks: a static the check can't see through (an anthem keeps
// its old conservative reading), and a counter on Valet itself, which
// changes what the doubling reads.
func TestDovehawkBesideValetStillAsksWhereTheOrderCanShow(t *testing.T) {
	for _, c := range []struct {
		name, typeLine, oracle string
		reason                 game.TriggerOrderReason
	}{
		{"Glorious Anthem", "Enchantment", taxGloriousAnthem, game.TriggerOrderReasonCharacteristic},
		{"Cathars' Crusade", "Enchantment", catharsCrusadeOracle, ""},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		valetBoard(t, g, me, c.name, c.typeLine, c.oracle)
		before := promptsByReason(t, c.reason)
		soldierEnters(t, g, me.ID)
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Errorf("%s: must keep the prompt", c.name)
			continue
		}
		if c.reason != "" {
			if got := promptsByReason(t, c.reason) - before; got != 1 {
				t.Errorf("%s: counted %v under %s; the prompt says %q", c.name, got, c.reason, ch.TriggerOrderWhy)
			}
		}
	}
}

// The tax half (8080101 t9): Mystic Remora beside Esper Sentinel on one
// opponent's spell, with Sword of the Squeak on the Sentinel. Paying, or
// drawing, can't change the Sword's count.
func TestTaxBatchUnderSwordOfTheSqueakDoesNotAsk(t *testing.T) {
	for _, s := range []struct {
		name, oracle string
		onBear       bool
	}{
		{"Sword of the Squeak", swordOfTheSqueakOracle, false},
	} {
		for _, pay := range []bool{false, true} {
			g, caster, taxer, ids := taxTable(t, taxRemora, taxSentinel)
			eq := effectstest.PushCatalogPermanent(g, taxer.ID, s.name, "Artifact — Equipment", s.oracle, false)
			host := ids[1]
			if s.onBear {
				host = effectstest.PushCatalogPermanent(g, taxer.ID, "Bear", "Creature — Bear", "", false)
			}
			effectstest.AttachForTest(t, g, eq, host)
			effectstest.PushLands(g, caster.ID, 6)
			effectstest.CastNoncreature(t, g)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("%s: asked for an order: %q", s.name, ch.TriggerOrderWhy)
			}
			settleTaxes(t, g, caster.ID, func(int) bool { return pay })
		}
	}
}
