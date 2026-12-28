package testss82v

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_31_costs_test.go — S8-31 one-offs: costs and special actions
// (#6479, batches g051–g052). Every test plays the real catalog entry
// through the engine.

const (
	s831SnowMercy    = "768ae935-3a06-4317-aee4-22ccc2ab84b8"
	s831Enforcermite = "b00d4b1a-bd7a-438c-9986-bd02282cb9f0"
	s831MyrEnforcer  = "2d8e1054-654f-42e8-8c29-12c3cf13a3eb"
)

func s831RegisteredFull(t *testing.T, name, oracle string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: registered as %q, %v, caveats %v; want its name, Full and none", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestS831SnowMercyGlobesDamagersAndTapsThroughFiveSymbols(t *testing.T) {
	s831RegisteredFull(t, "Snow Mercy", s831SnowMercy)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mercy := effectstest.PushCatalogPermanent(g, me.ID, "Snow Mercy", "Snow Enchantment", s831SnowMercy, true)
	hitter := effectstest.B12Creature(g, opp.ID, "Hitter", "Creature — Goblin", 2, 2)
	bystander := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 2, 2)
	effectstest.DealCombatDamageToPlayer(g, hitter, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, hitter, "globe"); got != 1 {
		t.Fatalf("%d globe counters on the creature that dealt damage, want 1", got)
	}
	if got := effectstest.CountersOn(g, bystander, "globe"); got != 0 {
		t.Fatalf("%d globe counters on a bystander, want 0", got)
	}
	effectstest.AdvanceToMain(t, g)

	// A tapped Snow Mercy can't pay the first {T}.
	effectstest.B02bSetTapped(g, mercy, true)
	if err := g.ActivateCatalogAbility(me.ID, mercy, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a tapped Snow Mercy paid {T}, {Q}, {T}, {Q}, {T}")
	}
	effectstest.B02bSetTapped(g, mercy, false)
	// A stun counter replaces the first {Q}'s untap (CR 122.1d), so the
	// second {T} can't be paid.
	effectstest.SetCounters(g, mercy, map[string]int{game.CounterStun: 1})
	if err := g.ActivateCatalogAbility(me.ID, mercy, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a stunned Snow Mercy paid its {Q}")
	}
	effectstest.SetCounters(g, mercy, map[string]int{})

	// Snow Mercy is not a creature, so arriving this turn doesn't stop it.
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, mercy, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if got := effectstest.CountCatalogEvents(g, game.EventTapCard, from); got != 3 {
		t.Errorf("%d tap events paying the cost, want 3", got)
	}
	if got := effectstest.CountCatalogEvents(g, game.EventUntapCard, from); got != 2 {
		t.Errorf("%d untap events paying the cost, want 2", got)
	}
	if !effectstest.PermanentTapped(g, mercy) {
		t.Error("Snow Mercy is untapped after paying its cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.PermanentTapped(g, hitter) {
		t.Error("the creature with a globe counter is untapped")
	}
	if effectstest.PermanentTapped(g, bystander) {
		t.Error("a creature with no globe counter was tapped")
	}
}

func TestS831EnforcermiteCountsPermanentsWithAffinity(t *testing.T) {
	s831RegisteredFull(t, "Sojourner's Enforcermite", s831Enforcermite)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Myr Enforcer", "Artifact Creature — Myr", s831MyrEnforcer, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Myr Enforcer", "Artifact Creature — Myr", s831MyrEnforcer, false)
	// Neither an artifact without affinity nor an opponent's permanent
	// with it counts.
	effectstest.B12Permanent(g, me.ID, "Plain Relic", "Artifact")
	effectstest.PushCatalogPermanent(g, opp.ID, "Myr Enforcer", "Artifact Creature — Myr", s831MyrEnforcer, false)
	id := effectstest.HandCardFull(me, "Sojourner's Enforcermite", "Artifact Creature — Frog Myr Salamander", "{6}", s831Enforcermite, nil)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "C", 3)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast for {3} with two permanents with affinity; want {4}")
	}
	effectstest.FillPoolColored(me, "C", 1)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast for {4}: %v", err)
	}
}

func TestS831AffinitycyclingFindsACardWithAffinity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Ornithopter", TypeLine: "Artifact Creature — Thopter"},
		game.Card{Name: "Myr Enforcer", TypeLine: "Artifact Creature — Myr", OracleID: s831MyrEnforcer},
	)
	id := effectstest.PushCatalogHandCard(me, "Sojourner's Enforcermite", "Artifact Creature — Frog Myr Salamander", s831Enforcermite)
	effectstest.FillPoolColored(me, "C", 2)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("affinitycycle: %v", err)
	}
	if !me.Graveyard.Contains(id) {
		t.Fatal("Sojourner's Enforcermite was not discarded")
	}
	if got := effectstest.AcCountEvents(g, game.EventCycle); got != 1 {
		t.Errorf("%d cycle events, want 1 (affinitycycling is cycling)", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Ornithopter") != uuid.Nil {
		t.Error("a card without affinity was offered")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Myr Enforcer")
	if !effectstest.B02bHandHasNamed(me, "Myr Enforcer") {
		t.Error("Myr Enforcer did not reach the hand")
	}
}

const (
	s831Compleated     = "8dcccb10-7f10-4be8-b945-4c87b6d2f052"
	s831CompleatedType = "Artifact Creature — Eldrazi Phyrexian Processor"
)

func s831SetPoison(g *game.Game, p *game.Player, n int) {
	g.WithWriteLock(func() {
		if p.Counters == nil {
			p.Counters = map[string]int{}
		}
		p.Counters[game.CounterPoison] = n
	})
}

func TestS831CompleatedCastTriggerMovesAnExiledCardAndPoisonsItsOwner(t *testing.T) {
	s831RegisteredFull(t, "That Which Was Compleated", s831Compleated)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := uuid.New()
	mine := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: theirs, Name: "Their Exiled", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	g.Exile.PushTop(game.Card{InstanceID: mine, Name: "My Exiled", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "That Which Was Compleated", TypeLine: s831CompleatedType,
		ManaCost: "{8}{C/P}{C/P}", Power: 10, Toughness: 10, OracleID: s831Compleated, Owner: me.ID, Controller: me.ID})
	effectstest.ToMainForCost(t, g)
	effectstest.FloatForTest(g, me, "CCCCCCCCC")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, PhyrexianLife: 1}); err != nil {
		t.Fatalf("cast paying one {C/P} with life: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no pick of an exiled card")
	}
	for _, o := range c.ChooseCards {
		if o == mine {
			t.Error("a card the caster owns was offered")
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, theirs)
	if !opp.Graveyard.Contains(theirs) {
		t.Fatal("the picked card is not in its owner's graveyard")
	}
	if got := opp.Counters[game.CounterPoison]; got != 2 {
		t.Errorf("its owner has %d poison counters, want 2", got)
	}
	if got := me.Counters[game.CounterPoison]; got != 0 {
		t.Errorf("the caster has %d poison counters, want 0", got)
	}
}

func TestS831CompleatedDeclinesThePick(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: theirs, Name: "Their Exiled", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "That Which Was Compleated", TypeLine: s831CompleatedType,
		ManaCost: "{8}{C/P}{C/P}", Power: 10, Toughness: 10, OracleID: s831Compleated, Owner: me.ID, Controller: me.ID})
	effectstest.ToMainForCost(t, g)
	effectstest.FloatForTest(g, me, "CCCCCCCCCC")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID)
	if !g.Exile.Contains(theirs) {
		t.Error("the card left exile on a decline")
	}
	if got := opp.Counters[game.CounterPoison]; got != 0 {
		t.Errorf("%d poison counters on a decline, want 0", got)
	}
}

func TestS831CompleatedAnnihilatorCountsEveryOpponentsPoison(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	tw := effectstest.PushCatalogPermanent(g, me.ID, "That Which Was Compleated", s831CompleatedType, s831Compleated, false)
	effectstest.PushAnnFodder(g, opp.ID, 5)
	s831SetPoison(g, opp, 1)
	s831SetPoison(g, third, 2)
	s831SetPoison(g, me, 4) // its controller's own poison does not count
	effectstest.DeclareAttack(t, g, opp.ID, tw)
	effectstest.AnnSettle(t, g, nil)
	if got := effectstest.AnnCountOn(g, opp.ID); got != 2 {
		t.Errorf("the defender has %d permanents left, want 2 (X = 1 + 2)", got)
	}
}

const s831GoldenOpportunity = "4e0854f8-de38-4574-9fc9-b340c88b2945"

func s831OnlyNamed(t *testing.T, g *game.Game, name string) uuid.UUID {
	t.Helper()
	var out uuid.UUID
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			out = c.InstanceID
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d permanents named %s, want 1", n, name)
	}
	return out
}

func TestS831GoldenOpportunityTapsABirdAndSacrificesAnArtifact(t *testing.T) {
	s831RegisteredFull(t, "A Golden Opportunity", s831GoldenOpportunity)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	saga := effectstest.CastCatalogSpell(t, g, "A Golden Opportunity", "Enchantment — Saga", s831GoldenOpportunity, nil)
	effectstest.PassPriorityAroundTable(t, g) // the Saga resolves
	effectstest.PassPriorityAroundTable(t, g) // chapter I
	goose := s831OnlyNamed(t, g, "Gilded Goose")
	relic := effectstest.B12Permanent(g, me.ID, "Relic", "Artifact")

	// Chapter II: pay with the Goose and the Relic.
	effectstest.AvacynNextChapter(t, g, me)
	if got := effectstest.LoreCountersOn(g, saga); got != 2 {
		t.Fatalf("%d lore counters, want 2", got)
	}
	effectstest.AnswerOwnPermanents(t, g, me.ID, goose)
	if !effectstest.PermanentTapped(g, goose) {
		t.Error("the Bird was not tapped")
	}
	effectstest.AnswerOwnPermanents(t, g, me.ID, relic)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountBattlefieldByName(g, "Relic") != 0 {
		t.Error("the artifact was not sacrificed")
	}
	s831OnlyNamed(t, g, "Golden Egg")

	// Chapter III: decline (the Goose untapped in the untap step).
	effectstest.AvacynNextChapter(t, g, me)
	effectstest.AnswerOwnPermanents(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountBattlefieldByName(g, "Golden Egg") != 1 {
		t.Error("a Golden Egg was conjured on a decline")
	}
	if effectstest.PermanentTapped(g, goose) {
		t.Error("the Bird was tapped on a decline")
	}
}

func TestS831GoldenOpportunityAsksNothingWithoutAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "A Golden Opportunity", "Enchantment — Saga", s831GoldenOpportunity, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	s831OnlyNamed(t, g, "Gilded Goose") // a Bird, but not an artifact
	// The Goose's Food token is an artifact: take it away.
	g.WithWriteLock(func() {
		kept := g.Battlefield.Cards[:0]
		for _, c := range g.Battlefield.Cards {
			if c.Name != "Food" {
				kept = append(kept, c)
			}
		}
		g.Battlefield.Cards = kept
	})
	effectstest.AvacynNextChapter(t, g, me)
	if c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID); c != nil {
		t.Fatal("asked to pay with no artifact to sacrifice")
	}
	if effectstest.CountBattlefieldByName(g, "Golden Egg") != 0 {
		t.Error("a Golden Egg was conjured with no payment")
	}
}

const s831InvasionSpecialist = "118473a2-51c4-47f2-a121-fcf62784648c"

func TestS831InvasionSpecialistBattlesPayMinusThreeInDefense(t *testing.T) {
	s831RegisteredFull(t, "Invasion Specialist", s831InvasionSpecialist)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Invasion Specialist", "Creature — Phyrexian Cleric", s831InvasionSpecialist, false)
	battle := effectstest.B12Permanent(g, me.ID, "My Siege", "Battle — Siege")
	effectstest.SetCounters(g, battle, map[string]int{game.CounterDefense: 5})
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Siege", "Battle — Siege")
	effectstest.SetCounters(g, theirs, map[string]int{game.CounterDefense: 5})
	effectstest.SetProtectorForTest(g, battle, opp.ID)
	effectstest.SetProtectorForTest(g, theirs, me.ID)
	effectstest.AdvanceToMain(t, g)
	effectstest.SeedLibrary(me, "A", "B", "C")

	if err := g.ActivateCatalogAbility(opp.ID, theirs, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("a battle the Specialist's controller doesn't control had the ability")
	}
	hand, life := me.Hand.Size(), me.Life
	if err := g.ActivateCatalogAbility(me.ID, battle, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if got := effectstest.CountersOn(g, battle, game.CounterDefense); got != 2 {
		t.Errorf("%d defense counters after paying -3, want 2", got)
	}
	if got := effectstest.CountersOn(g, battle, game.CounterLoyalty); got != 0 {
		t.Errorf("%d loyalty counters on the battle, want 0", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 || me.Life != life-1 {
		t.Errorf("hand %d -> %d, life %d -> %d; want +1 card and -1 life", hand, me.Hand.Size(), life, me.Life)
	}
	// CR 606.3: once each turn per permanent; CR 606.6: not with two.
	effectstest.SetCounters(g, battle, map[string]int{game.CounterDefense: 5})
	if err := g.ActivateCatalogAbility(me.ID, battle, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("a second loyalty activation of the battle this turn was allowed")
	}
}

func TestS831InvasionSpecialistNeedsThreeDefenseCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Invasion Specialist", "Creature — Phyrexian Cleric", s831InvasionSpecialist, false)
	battle := effectstest.B12Permanent(g, me.ID, "My Siege", "Battle — Siege")
	effectstest.SetCounters(g, battle, map[string]int{game.CounterDefense: 2, game.CounterLoyalty: 5})
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, battle, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated with two defense counters (loyalty counters don't pay)")
	}
}

const s831LazierGoblin = "a1ac2c7b-f2cc-46dc-91e8-411e989473eb"

func TestS831LazierGoblinAttacksOnlyOnceMotivated(t *testing.T) {
	s831RegisteredFull(t, "Lazier Goblin", s831LazierGoblin)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gob := effectstest.PushCatalogPermanent(g, me.ID, "Lazier Goblin", "Creature — Goblin", s831LazierGoblin, false)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	if err := effectstest.DeclareResult(g, gob, opp.ID); err == nil {
		t.Fatal("an unmotivated Lazier Goblin attacked")
	}
	// Motivate is sorcery speed: not in the declare attackers step.
	effectstest.FillPoolColored(me, "R", 4)
	if err := g.ActivateCatalogAbility(me.ID, gob, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("motivate was activated outside a main phase")
	}
	g2 := effectstest.NewCatalogGame(t)
	me, opp = g2.Seats[0], g2.Seats[1]
	gob = effectstest.PushCatalogPermanent(g2, me.ID, "Lazier Goblin", "Creature — Goblin", s831LazierGoblin, false)
	effectstest.AdvanceToMain(t, g2)
	effectstest.FillPoolColored(me, "R", 4)
	if err := g2.ActivateCatalogAbility(me.ID, gob, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("motivate: %v", err)
	}
	// Paying the cost is what counts: the ability need not resolve.
	effectstest.AdvanceToDeclareAttackersOf(t, g2, 0)
	if err := effectstest.DeclareResult(g2, gob, opp.ID); err != nil {
		t.Errorf("a motivated Lazier Goblin may not attack: %v", err)
	}
}

func TestS831LazierGoblinNewControllerMustMotivateToBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gob := effectstest.PushCatalogPermanent(g, me.ID, "Lazier Goblin", "Creature — Goblin", s831LazierGoblin, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "R", 4)
	if err := g.ActivateCatalogAbility(me.ID, gob, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("motivate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The opponent gains control of it: they have not paid.
	g.WithWriteLock(func() {
		g.GainControlForEffect(uuid.New(), gob, opp.ID, game.IndefiniteDuration(), "test — take Lazier Goblin")
	})
	attacker := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.BrAttack(t, g, attacker)
	err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: gob, Attacker: attacker}})
	refused := effectstest.BrRefusal(t, err, game.BlockReasonCantBlockAttacker)
	if !strings.Contains(refused.Sentence(uuid.Nil), "motivate") {
		t.Errorf("refused for another reason: %s", refused.Sentence(uuid.Nil))
	}
}

const (
	s831Dan   = "818bf2bb-7fb0-4270-ba6c-b32bce4528d1"
	s831Torch = "10d33e95-3e5d-447e-ba4a-acd3c33b4045"
)

// s831CastTorchBargainingBear casts Torch the Tower at `target`, bargaining
// a nontoken, non-artifact, non-enchantment creature.
func s831CastTorchBargainingBear(g *game.Game, me *game.Player, bear, target uuid.UUID) (uuid.UUID, error) {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Torch the Tower", TypeLine: "Instant", OracleID: s831Torch,
		ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	effectstest.FillPoolColored(me, "R", 1)
	return id, g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.Pr6Card(target),
		OptionalCosts: []int{0}, SacrificeIDs: []uuid.UUID{bear}})
}

func TestS831DanLetsAnyPermanentBargainAndCopiesTheSpell(t *testing.T) {
	s831RegisteredFull(t, "Dan, Shrewd Trader", s831Dan)
	// Without Dan, a plain creature can't be bargained.
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 7, 7)
	if _, err := s831CastTorchBargainingBear(g, me, bear, big); err == nil {
		t.Fatal("a creature was bargained without Dan")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Dan, Shrewd Trader", "Legendary Creature — Human Gamer", s831Dan, false)
	bear = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	big = effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 7, 7)
	other := effectstest.B12Creature(g, opp.ID, "Other", "Creature — Giant", 7, 7)
	if _, err := s831CastTorchBargainingBear(g, me, bear, big); err != nil {
		t.Fatalf("bargaining a creature with Dan: %v", err)
	}
	if effectstest.CountBattlefieldByName(g, "Bear") != 0 {
		t.Fatal("the bargained creature is still on the battlefield")
	}
	// Dan's trigger copies the bargained spell; the copy takes a new target.
	retargeted := false
	for i := 0; i < 40 && !effectstest.StackFullyEmpty(g); i++ {
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, me.ID, effectstest.Pr6Card(other)[0]); err != nil {
				t.Fatalf("retarget: %v", err)
			}
			retargeted = true
			continue
		}
		if effectstest.ScryChoiceFor(g, me.ID) != nil {
			effectstest.AnswerScryKeepAll(t, g, me.ID)
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	if !retargeted {
		t.Fatal("no copy was offered a new target")
	}
	if got := effectstest.DamageOn(t, g, other); got != 3 {
		t.Errorf("the copy's new target took %d damage, want 3 (the copy is bargained too)", got)
	}
	if got := effectstest.DamageOn(t, g, big); got != 3 {
		t.Errorf("the original's target took %d damage, want 3", got)
	}
}

func TestS831DanIgnoresAnUnbargainedSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Dan, Shrewd Trader", "Legendary Creature — Human Gamer", s831Dan, false)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 7, 7)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Torch the Tower", TypeLine: "Instant", OracleID: s831Torch,
		ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	effectstest.FillPoolColored(me, "R", 1)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.Pr6Card(big)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if n := len(g.StackMeta); n != 1 {
		t.Errorf("%d items on the stack, want only the spell", n)
	}
}

var s831Bow = effectstest.SchemeFixture{Oracle: "9a7dd3fd-3b60-43f5-8526-769af407cd3e", Name: "Bow to My Command", Ongoing: true}

func TestS831BowToMyCommandChoosesAsSetInMotionAndCanBeTappedAway(t *testing.T) {
	s831RegisteredFull(t, "Bow to My Command", s831Bow.Oracle)
	g, arch := effectstest.NewSchemeGame(t, s831Bow)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.SchemeID(g, arch, s831Bow.Oracle)
	if !effectstest.SchemeFaceUp(g, arch, s831Bow.Oracle) {
		t.Fatal("the scheme was not set in motion")
	}
	// The choice is no trigger: nothing from the scheme is on the stack.
	if n := effectstest.ItemsFromScheme(g, id); n != 0 {
		t.Fatalf("%d stack items from the scheme, want 0 (an as-set-in-motion choice)", n)
	}
	opp1 := g.Seats[(arch.Seat+1)%len(g.Seats)]
	effectstest.AnswerChosenPlayer(t, g, arch.ID, opp1.ID)
	if c, ok := g.FaceUpSchemeForEffect(id); !ok || c.ChosenPlayer != opp1.ID {
		t.Fatalf("chosen player %v, want %v", c.ChosenPlayer, opp1.ID)
	}
	big := effectstest.PushVanillaCreature(g, opp1.ID, "Big", 5, 5)
	mid := effectstest.PushVanillaCreature(g, opp1.ID, "Mid", 4, 4)
	small := effectstest.PushVanillaCreature(g, opp1.ID, "Small", 2, 2)

	effectstest.EndTurn(t, g) // the chosen player's turn
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := effectstest.DeclareResult(g, big, arch.ID); err == nil {
		t.Error("a creature the chosen player controls attacked the archenemy")
	}

	// Their end step: 5 + 2 is not enough; 5 + 4 abandons the scheme.
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, opp1.ID)
	if c == nil {
		t.Fatal("the chosen player was not offered the tap")
	}
	if err := g.ResolveOwnPermanents(c.ID, opp1.ID, []uuid.UUID{big, small}); err == nil {
		t.Fatal("creatures with total power 7 were accepted")
	}
	effectstest.AnswerOwnPermanents(t, g, opp1.ID, big, mid)
	if !effectstest.IsTapped(g, big) || !effectstest.IsTapped(g, mid) || effectstest.IsTapped(g, small) {
		t.Error("the chosen creatures were not the ones tapped")
	}
	if effectstest.SchemeFaceUp(g, arch, s831Bow.Oracle) {
		t.Error("the scheme was not abandoned")
	}
}

func TestS831BowToMyCommandDeclineKeepsTheScheme(t *testing.T) {
	g, arch := effectstest.NewSchemeGame(t, s831Bow)
	effectstest.AdvanceToMain(t, g)
	opp1 := g.Seats[(arch.Seat+1)%len(g.Seats)]
	effectstest.AnswerChosenPlayer(t, g, arch.ID, opp1.ID)
	effectstest.PushVanillaCreature(g, opp1.ID, "Big", 9, 9)
	effectstest.EndTurn(t, g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOwnPermanents(t, g, opp1.ID)
	if !effectstest.SchemeFaceUp(g, arch, s831Bow.Oracle) {
		t.Error("a decline abandoned the scheme")
	}
}

const s831ShadowmoorDraw = "6b0106d1-a2a3-42f8-ae98-c27a7a9493d6"

func s831ColoredCreature(g *game.Game, owner uuid.UUID, name, color string, tapped bool) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Merfolk", Power: 1, Toughness: 1,
		Colors: []string{color}, Owner: owner, Controller: owner, Tapped: tapped,
	})
}

func TestS831ShadowmoorDrawSpellUntapsCreaturesToPay(t *testing.T) {
	s831RegisteredFull(t, "Shadowmoor Draw Spell", s831ShadowmoorDraw)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.SeedLibrary(me, "A", "B", "C")
	blue := s831ColoredCreature(g, me.ID, "Blue", "U", true)
	green1 := s831ColoredCreature(g, me.ID, "Green One", "G", true)
	green2 := s831ColoredCreature(g, me.ID, "Green Two", "G", true)
	awake := s831ColoredCreature(g, me.ID, "Awake", "U", false)
	stunned := s831ColoredCreature(g, me.ID, "Stunned", "U", true)
	effectstest.SetCounters(g, stunned, map[string]int{game.CounterStun: 1})
	cast := func(ids ...uuid.UUID) (uuid.UUID, error) {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Shadowmoor Draw Spell", TypeLine: "Instant", ManaCost: "{3}{U}",
			OracleID: s831ShadowmoorDraw, Owner: me.ID, Controller: me.ID})
		return id, g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, TapIDs: ids})
	}
	effectstest.FillPoolColored(me, "C", 1)
	if _, err := cast(awake, green1, green2); err == nil {
		t.Fatal("an untapped creature paid an untap convoke")
	}
	if _, err := cast(stunned, green1, green2); err == nil {
		t.Fatal("a creature with a stun counter paid an untap convoke")
	}
	hand := me.Hand.Size()
	from := len(g.Events)
	if _, err := cast(blue, green1, green2); err != nil {
		t.Fatalf("cast untapping three creatures and paying {1}: %v", err)
	}
	for _, id := range []uuid.UUID{blue, green1, green2} {
		if effectstest.IsTapped(g, id) {
			t.Error("a creature named for untap convoke is still tapped")
		}
	}
	if got := effectstest.CountCatalogEvents(g, game.EventUntapCard, from); got != 3 {
		t.Errorf("%d untap events, want 3", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The cast card was pushed after `hand` was read, so it nets out.
	if me.Hand.Size() != hand+2 {
		t.Errorf("hand %d -> %d, want two cards drawn", hand, me.Hand.Size())
	}
}

const (
	s831Prophet    = "25bd2d7a-1134-443e-99c4-fe75c87265ad"
	s831TestWalker = "test-s831-walker"
)

func s831RegisterTestWalker(t *testing.T) {
	t.Helper()
	nothing := func(*game.Game, *game.StackItem) error { return nil }
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: s831TestWalker, Name: "S831 Walker", Completeness: effects.CompletenessFull, StartingLoyalty: 3,
		Activated: []effects.ActivatedAbility{
			{Label: "+1: Nothing.", Cost: effects.LoyaltyCost(1), Effect: nothing},
			{Label: "−3: Nothing.", Cost: effects.LoyaltyCost(-3), Effect: nothing},
		},
	})
}

func TestS831ProphetBeholdsAPlaneswalkerWhoseLoyaltyCostsRise(t *testing.T) {
	s831RegisteredFull(t, "Prophet of the Planeswalker", s831Prophet)
	s831RegisterTestWalker(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	walker := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: walker, Name: "S831 Walker", TypeLine: "Legendary Planeswalker — Test",
		OracleID: s831TestWalker, Owner: me.ID, Controller: me.ID, Counters: map[string]int{game.CounterLoyalty: 2}})
	// Before the Prophet, a −3 needs three loyalty (CR 606.6).
	if err := g.Clone().ActivateCatalogAbility(me.ID, walker, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a −3 was activated at two loyalty before the Prophet")
	}
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Prophet of the Planeswalker", TypeLine: "Creature — Human Cleric",
		OracleID: s831Prophet, ManaCost: "{1}{W}", Power: 1, Toughness: 4})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no behold prompt")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, walker)
	// −3 is now −2 (CR 606.5), payable at two.
	if err := g.ActivateCatalogAbility(me.ID, walker, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the −3 (now −2) at two loyalty: %v", err)
	}
	if got := effectstest.CountersOn(g, walker, game.CounterLoyalty); got != 0 {
		t.Errorf("%d loyalty after the −2, want 0", got)
	}
}

func TestS831ProphetBeholdsFromHandAndTheChangeIsPerpetual(t *testing.T) {
	s831RegisterTestWalker(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	inHand := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: inHand, Name: "S831 Walker", TypeLine: "Legendary Planeswalker — Test",
		OracleID: s831TestWalker, Owner: me.ID, Controller: me.ID})
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Prophet of the Planeswalker", TypeLine: "Creature — Human Cleric",
		OracleID: s831Prophet, ManaCost: "{1}{W}", Power: 1, Toughness: 4})
	effectstest.PassPriorityAroundTable(t, g)
	from := len(g.Events)
	effectstest.AnswerChooseCards(t, g, me.ID, inHand)
	if effectstest.CountCatalogEvents(g, game.EventRevealCards, from) == 0 {
		t.Error("the planeswalker card beheld from the hand was not revealed")
	}
	found := false
	for _, c := range me.Hand.Cards {
		if c.InstanceID != inHand {
			continue
		}
		for _, p := range c.Perpetual {
			if p.Mod.Kind == game.ModPerpetualLoyaltyCostAdd && p.Mod.Amount == 1 {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("the beheld card did not perpetually gain the loyalty cost addition")
	}
	// On the battlefield its +1 is a +2.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, inHand); err != nil {
		t.Fatalf("move the beheld card onto the battlefield: %v", err)
	}
	onField := s831OnlyNamed(t, g, "S831 Walker") // enters with three loyalty
	if err := g.ActivateCatalogAbility(me.ID, onField, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate +1: %v", err)
	}
	if got := effectstest.CountersOn(g, onField, game.CounterLoyalty); got != 5 {
		t.Errorf("%d loyalty after the +1 (now +2), want 5", got)
	}
}
