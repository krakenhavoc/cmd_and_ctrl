package testss82v

import (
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
