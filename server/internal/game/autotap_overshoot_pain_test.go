package game

import (
	"testing"

	"github.com/google/uuid"
)

// #7033, seed 37318 r6: Cayth, Famed Mechanist {1}{U}{R}{W} was paid with
// an Island, Path of Ancestry, Talisman of Impulse's {R} (1 damage) and
// Urza's Tower's {C}{C}{C}, floating two, beside a spare Island that pays
// the generic in full. overshoots gave up once the Talisman (a pain
// source of one mana, with no surplus to float) was in the plan.
func TestAutoTapLeavesUrzasTowerBesideATalismanForASpareIsland(t *testing.T) {
	g := newActiveGame(t)
	toMainPhase(t, g)
	const talismanOracle = "test-overshoot-talisman"
	const resilienceOracle = "test-overshoot-resilience"
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case talismanOracle:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{U|R}", Label: "Add {U} or {R}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		case resilienceOracle:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{B|G}", Label: "Add {B} or {G}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
	me := g.Seats[0]
	pushLandFor(g, me, "Island", "Basic Land — Island")
	pushLandFor(g, me, "Island", "Basic Land — Island")
	pushPlannerSource(g, me, "Path of Ancestry", "Land", "", tapAbility("{W|U|R}"))
	talisman := pushBattlefieldForTest(g, me.ID, "Talisman of Impulse", "Artifact", talismanOracle)
	pushBattlefieldForTest(g, me.ID, "Talisman of Resilience", "Artifact", resilienceOracle)
	pushPlannerSource(g, me, "Urza's Mine", "Land — Urza's Mine", "", tapAbility("{C}{C}"))
	pushPlannerSource(g, me, "Urza's Power Plant", "Land — Urza's Power-Plant", "", tapAbility("{C}{C}"))
	tower := pushPlannerSource(g, me, "Urza's Tower", "Land — Urza's Tower", "", tapAbility("{C}{C}{C}"))
	me.Life = 40
	pushHandSpell(me, "Beast Within", "Instant", "{2}{G}")
	pushHandSpell(me, "Black Market Connections", "Enchantment", "{2}{B}")
	pushHandSpell(me, "Ulalek, Fused Atrocity", "Creature — Eldrazi", "{C/W}{C/U}{C/B}{C/R}{C/G}")

	if err := castAutoTapped(g, me, "{1}{U}{R}{W}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}{R}{W}: %v", err)
	}
	if isTapped(t, g, tower) {
		t.Error("Urza's Tower was tapped for a lone {1} beside a spare Island")
	}
	if !isTapped(t, g, talisman) {
		t.Error("the Talisman, the only other red, was not tapped")
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, me.ManaPool)
	}
}

// Guard (#6933's bound): a dear source of more than one mana still keeps
// a plan from counting as an overshoot.
func TestOvershootsStillIgnoresAPlanThatFloatsADearSurplus(t *testing.T) {
	short := ParsedCost{Generic: 1}
	tomb := tapSource{CardID: uuid.New(), Ref: "a", Slots: make([]ProducedManaEntry, 2), Pain: 2}
	if overshoots(tapPlan{{CardID: tomb.CardID, Ref: "a"}}, []tapSource{tomb}, short) {
		t.Error("a two-mana pain source for {1} counted as an overshoot")
	}
	talisman := tapSource{CardID: uuid.New(), Ref: "b", Slots: make([]ProducedManaEntry, 1), Pain: 1}
	tower := tapSource{CardID: uuid.New(), Ref: "c", Slots: make([]ProducedManaEntry, 3)}
	plan := tapPlan{{CardID: talisman.CardID, Ref: "b"}, {CardID: tower.CardID, Ref: "c"}}
	if !overshoots(plan, []tapSource{talisman, tower}, ParsedCost{Generic: 2}) {
		t.Error("Urza's Tower floating two beside a one-mana Talisman did not count")
	}
}
