package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d031_cards_test.go — S82 gap batch d031 (#5609): Legions. Every test
// plays the real catalog entry through the engine.

const (
	d031Warhawk     = "7d3e5d95-2658-4c1a-9ed3-df1f554d87ea"
	d031Crawler     = "7fc60ae2-75fc-49e1-9d56-aa5a43844210"
	d031Gatekeeper  = "a7726d8c-7539-43bc-9614-418fa12c0912"
	d031Pathmage    = "c5c5f3f4-42e3-4d60-b6b1-8411ac51ce4e"
	d031Clickslith  = "436f9a5d-ec26-4c88-9851-b88fe742fa67"
	d031Cavalry     = "fe4af83a-3554-44cd-94ed-18b773cf6d60"
	d031Operative   = "c1f33eac-0f85-4f0f-8562-1737b5f6b23a"
	d031CrookclawEl = "9b851461-d258-41c4-bd0a-d24d5f1be6b2"
	d031Mender      = "6072c129-9525-4630-b31a-d5d61a944d02"
	d031Sanctifier  = "7e81539e-b790-41eb-bd5e-d1de130b46a1"
)

func TestS82OldD031EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d031Warhawk: "Aven Warhawk", d031Crawler: "Canopy Crawler", d031Gatekeeper: "Celestial Gatekeeper",
		d031Pathmage: "Cephalid Pathmage", d031Clickslith: "Clickslither", d031Cavalry: "Cloudreach Cavalry",
		d031Operative: "Covert Operative", d031CrookclawEl: "Crookclaw Elder", d031Mender: "Daru Mender",
		d031Sanctifier: "Daru Sanctifier",
	} {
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

func TestS82OldD031MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, cost string }{
		{"Daru Mender", d031Mender, "{W}"},
		{"Daru Sanctifier", d031Sanctifier, "{1}{W}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.FaceDown.FaceUpCost != tc.cost || ac.ManaCost != effects.MorphCastCost {
			t.Errorf("%s: morph %+v, want face-up %s", tc.name, ac, tc.cost)
		}
	}
}

func d031Main(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// d031CantBeBlocked reports whether a creature of the other seat cannot be
// declared as a blocker of `attacker`, attacking the other seat in this turn's
// declare-blockers step.
func d031CantBeBlocked(t *testing.T, g *game.Game, attacker uuid.UUID) bool {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	_ = me
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	return g.DeclareBlocker(blocker, attacker) != nil
}

func d031Amplify(t *testing.T, name, typeLine, oracle, cost string, hand ...[2]string) int {
	t.Helper()
	g, me, _ := d031Main(t)
	for _, h := range hand {
		effectstest.HandCard(me, h[0], h[1])
	}
	id := effectstest.CastWithCost(t, g, name, typeLine, cost, oracle)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.EntryRevealChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no amplify reveal prompt")
	}
	effectstest.AnswerEntryReveal(t, g, me.ID, c.ChooseCards...)
	effectstest.PassPriorityAroundTable(t, g)
	return effectstest.CounterOn(g, id, game.CounterPlusOne)
}

func TestS82OldD031AvenWarhawkAmplifiesOverBirdsAndSoldiers(t *testing.T) {
	got := d031Amplify(t, "Aven Warhawk", "Creature — Bird Soldier", d031Warhawk, "{4}{W}",
		[2]string{"A Bird", "Creature — Bird"}, [2]string{"A Soldier", "Creature — Soldier"},
		[2]string{"A Bird Soldier", "Creature — Bird Soldier"}, [2]string{"A Bear", "Creature — Bear"})
	if got != 3 {
		t.Errorf("enters with %d counters, want 3: one for each Bird or Soldier card revealed", got)
	}
}

func TestS82OldD031CanopyCrawlerPumpsByItsCounters(t *testing.T) {
	g, me, _ := d031Main(t)
	crawler := effectstest.B12Push(g, me.ID, "Canopy Crawler", "Creature — Beast", d031Crawler, 2, 2)
	effectstest.PutCounters(t, g, crawler, game.CounterPlusOne, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Pr7Activate(t, g, me.ID, crawler, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("the target is %d/%d, want 4/4", p, tough)
	}
}

func TestS82OldD031CelestialGatekeeperExilesItselfAndReturnsBirdsAndClerics(t *testing.T) {
	g, me, _ := d031Main(t)
	gk := effectstest.B12Push(g, me.ID, "Celestial Gatekeeper", "Creature — Bird Cleric", d031Gatekeeper, 2, 2)
	var yard []uuid.UUID
	for _, tc := range []struct{ name, tl string }{{"Bird A", "Creature — Bird"}, {"Cleric B", "Creature — Human Cleric"}, {"Bear C", "Creature — Bear"}} {
		id := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: tc.name, TypeLine: tc.tl, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
		yard = append(yard, id)
	}
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), gk, 2) })
	g.RunStateChecksForTest()
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the dies trigger")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, effectstest.CardRefs(yard[0], yard[1])); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range yard[:2] {
		if !g.Battlefield.Contains(id) {
			t.Errorf("target %s did not return", id)
		}
	}
	if g.Battlefield.Contains(yard[2]) {
		t.Error("a Bear that was not a target returned")
	}
	if !g.Exile.Contains(gk) {
		t.Error("the Gatekeeper is not in exile")
	}
}

func TestS82OldD031CephalidPathmageCantBeBlockedAndGivesUnblockable(t *testing.T) {
	g, me, _ := d031Main(t)
	pm := effectstest.B12Push(g, me.ID, "Cephalid Pathmage", "Creature — Octopus Wizard", d031Pathmage, 1, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Pr7Activate(t, g, me.ID, pm, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	if g.Battlefield.Contains(pm) {
		t.Error("the Pathmage was not sacrificed")
	}
	if !d031CantBeBlocked(t, g, bear) {
		t.Error("the target can still be blocked")
	}
}

func TestS82OldD031CovertOperativeCantBeBlocked(t *testing.T) {
	g, me, _ := d031Main(t)
	op := effectstest.B12Push(g, me.ID, "Covert Operative", "Creature — Human Wizard", d031Operative, 3, 2)
	if !d031CantBeBlocked(t, g, op) {
		t.Error("can be blocked")
	}
}

func TestS82OldD031ClickslitherSacrificesAGoblinForPlusTwoAndTrample(t *testing.T) {
	g, me, _ := d031Main(t)
	cs := effectstest.B12Push(g, me.ID, "Clickslither", "Creature — Insect", d031Clickslith, 3, 3)
	gob := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, cs, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("sacrificed a non-Goblin")
	}
	effectstest.Pr7Activate(t, g, me.ID, cs, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{gob}})
	if p, tough := effectstest.EffectivePTOf(t, g, cs); p != 5 || tough != 5 {
		t.Errorf("Clickslither is %d/%d, want 5/5", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, cs, "trample") {
		t.Error("no trample")
	}
}

func TestS82OldD031CloudreachCavalryNeedsABird(t *testing.T) {
	g, me, _ := d031Main(t)
	cav := effectstest.B12Push(g, me.ID, "Cloudreach Cavalry", "Creature — Human Soldier", d031Cavalry, 1, 1)
	if p, _ := effectstest.EffectivePTOf(t, g, cav); p != 1 || effectstest.HasEffectiveKeyword(t, g, cav, "flying") {
		t.Fatalf("with no Bird it is %d power, flying %v", p, effectstest.HasEffectiveKeyword(t, g, cav, "flying"))
	}
	effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
	if p, tough := effectstest.EffectivePTOf(t, g, cav); p != 3 || tough != 3 {
		t.Errorf("with a Bird it is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, cav, "flying") {
		t.Error("no flying with a Bird")
	}
}

func TestS82OldD031CrookclawElderDrawsAndGrantsFlying(t *testing.T) {
	g, me, _ := d031Main(t)
	elder := effectstest.B12Push(g, me.ID, "Crookclaw Elder", "Creature — Bird Wizard", d031CrookclawEl, 3, 2)
	bird := effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
	wiz := effectstest.B12Creature(g, me.ID, "Wizard", "Creature — Human Wizard", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, elder, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{elder, bear}}); err == nil {
		t.Fatal("a non-Bird paid the draw cost")
	}
	hand := len(me.Hand.Cards)
	effectstest.Pr7Activate(t, g, me.ID, elder, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{elder, bird}})
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d, want %d", len(me.Hand.Cards), hand+1)
	}
	if !effectstest.PermanentTapped(g, elder) || !effectstest.PermanentTapped(g, bird) {
		t.Error("the two Birds did not tap to pay")
	}
	// The Elder is tapped now, so only one untapped Wizard remains.
	if err := g.ActivateCatalogAbility(me.ID, elder, 1, game.ActivateAbilityParams{TapIDs: []uuid.UUID{elder, wiz}, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("tapped an already tapped Wizard")
	}
	wiz2 := effectstest.B12Creature(g, me.ID, "Wizard 2", "Creature — Human Wizard", 1, 1)
	effectstest.Pr7Activate(t, g, me.ID, elder, 1, game.ActivateAbilityParams{TapIDs: []uuid.UUID{wiz, wiz2}, Targets: effectstest.CardRefs(bear)})
	if !effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("the target has no flying")
	}
}

func TestS82OldD031DaruSanctifierDestroysAnEnchantmentWhenTurnedFaceUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ench := effectstest.B12Permanent(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Some Enchantment", "Enchantment")
	id := effectstest.CastWithAltCost(t, g, "Daru Sanctifier", "Creature — Human Cleric", d031Sanctifier, "morph")
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("W", "C")...) })
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: ench}); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ench) {
		t.Error("the enchantment is still on the battlefield")
	}
}
