package testsu

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// variable_target_counts_cards_test.go — the S82 seam
// variable-target-counts (#5458): Erebos's Intervention (#5514), Waxmane
// Baku (#5602) and Reap (#5628). CR 601.2c: the number of targets is
// fixed before they are chosen.

const (
	vtcErebosOracle  = "e078585e-7058-4746-a884-3c9a14630a1b"
	vtcWaxmaneOracle = "bb23221a-f1d0-421d-9769-132e2b26b804"
	vtcReapOracle    = "7fcb8472-1e77-4dcd-b18f-8abf8806da08"
)

func TestVariableTargetCountCardsAreRegisteredAndWhole(t *testing.T) {
	for _, id := range []string{vtcErebosOracle, vtcWaxmaneOracle, vtcReapOracle} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Fatalf("%s not registered", id)
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: Completeness = %v, Caveats = %v", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// vtcSpellInHand puts a catalog spell in the active seat's hand and walks
// to its main phase.
func vtcSpellInHand(t *testing.T, g *game.Game, name, typeLine, oracle, cost string) (*game.Player, uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost,
			Owner: me.ID, Controller: me.ID})
	})
	return me, id
}

func vtcGraveRefs(mode int, ids ...uuid.UUID) []game.TargetRef {
	out := make([]game.TargetRef, 0, len(ids))
	for _, id := range ids {
		out = append(out, effectstest.ModeRef(game.TargetCard, id, mode, 0))
	}
	return out
}

// CR 601.2c with the second bullet: X=2 lets up to four cards be
// targeted, and each is exiled.
func TestErebossInterventionExilesUpToTwiceX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell := vtcSpellInHand(t, g, "Erebos's Intervention", "Instant", vtcErebosOracle, "{X}{B}")
	opp := g.Seats[1]
	a := effectstest.GraveCreature(me, "Mine A", "{1}")
	b := effectstest.GraveCreature(me, "Mine B", "{1}")
	c := effectstest.GraveCreature(opp, "Theirs C", "{2}")
	d := effectstest.GraveCreature(opp, "Theirs D", "{2}")
	effectstest.FloatMana(t, g, me, "{B}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: 2, Modes: []int{1},
		Targets: vtcGraveRefs(0, a, b, c, d), Strict: true}); err != nil {
		t.Fatalf("cast X=2 naming four cards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b, c, d} {
		if !g.Exile.Contains(id) {
			t.Errorf("card %v was not exiled", id)
		}
	}
}

// The ceiling is twice X, not more: five cards at X=2 is refused, and
// fewer is fine (up to).
func TestErebossInterventionRefusesMoreThanTwiceX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell := vtcSpellInHand(t, g, "Erebos's Intervention", "Instant", vtcErebosOracle, "{X}{B}")
	var ids []uuid.UUID
	for _, n := range []string{"A", "B", "C", "D", "E"} {
		ids = append(ids, effectstest.GraveCreature(me, "Mine "+n, "{1}"))
	}
	effectstest.FloatMana(t, g, me, "{B}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: 2, Modes: []int{1},
		Targets: vtcGraveRefs(0, ids...), Strict: true}); err == nil {
		t.Fatal("five targets at X=2 were accepted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: 2, Modes: []int{1},
		Targets: vtcGraveRefs(0, ids[0]), Strict: true}); err != nil {
		t.Fatalf("one target at X=2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ids[0]) || g.Exile.Contains(ids[1]) {
		t.Error("only the named card should be exiled")
	}
}

// The first bullet: -X/-X until end of turn and X life.
func TestErebossInterventionShrinksAndGainsX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, spell := vtcSpellInHand(t, g, "Erebos's Intervention", "Instant", vtcErebosOracle, "{X}{B}")
	opp := g.Seats[1]
	big := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("Big", "", 5, 5))
	life := me.Life
	effectstest.FloatMana(t, g, me, "{B}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{XValue: 2, Modes: []int{0},
		Targets: []game.TargetRef{effectstest.ModeRef(game.TargetCard, big, 0, 0)}, Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if p, tough := effectstest.EffectivePTOf(t, g, big); p != 3 || tough != 3 {
		t.Errorf("the creature is %d/%d, want 3/3", p, tough)
	}
	if me.Life != life+2 {
		t.Errorf("life %d, want %d", me.Life, life+2)
	}
}

// Waxmane Baku: CR 602.2b, the counters removed fix the count.
func TestWaxmaneBakuTapsAsManyCreaturesAsKiCountersRemoved(t *testing.T) {
	g, me, opp := effectstest.P7Table(t)
	baku := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Waxmane Baku", vtcWaxmaneOracle, 2, 2))
	effectstest.PfAddCounters(g, baku, "ki", 3)
	a := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("A", "", 2, 2))
	b := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("B", "", 2, 2))
	c := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("C", "", 2, 2))
	// Two counters, one target: refused. Two counters, three targets:
	// refused.
	if err := g.ActivateCatalogAbility(me.ID, baku, 0, game.ActivateAbilityParams{
		CounterCounts: []int{2}, Targets: effectstest.CardRefs(a)}); !errors.Is(err, game.ErrInvalidParam) {
		t.Fatalf("two counters, one target: err = %v, want ErrInvalidParam", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, baku, 0, game.ActivateAbilityParams{
		CounterCounts: []int{2}, Targets: effectstest.CardRefs(a, b, c)}); err == nil {
		t.Fatal("two counters, three targets was accepted")
	}
	effectstest.P7Activate(t, g, me, baku, 0, game.ActivateAbilityParams{CounterCounts: []int{2}, Targets: effectstest.CardRefs(a, b)})
	for _, id := range []uuid.UUID{a, b} {
		if c, _ := effectstest.BattlefieldCard(g, id); !c.Tapped {
			t.Errorf("%s is untapped", c.Name)
		}
	}
	if cc, _ := effectstest.BattlefieldCard(g, c); cc.Tapped {
		t.Error("the creature not targeted was tapped")
	}
	if n := effectstest.CountersOn(g, baku, "ki"); n != 1 {
		t.Errorf("%d ki counters left, want 1", n)
	}
}

// More counters than the Baku holds can't be removed (CR 118.3).
func TestWaxmaneBakuCantRemoveMoreKiThanItHas(t *testing.T) {
	g, me, opp := effectstest.P7Table(t)
	baku := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Waxmane Baku", vtcWaxmaneOracle, 2, 2))
	effectstest.PfAddCounters(g, baku, "ki", 1)
	a := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("A", "", 2, 2))
	b := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("B", "", 2, 2))
	if err := g.ActivateCatalogAbility(me.ID, baku, 0, game.ActivateAbilityParams{
		CounterCounts: []int{2}, Targets: effectstest.CardRefs(a, b)}); err == nil {
		t.Fatal("two ki counters were removed from a Baku holding one")
	}
}

func vtcReapCast(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, spell := vtcSpellInHand(t, g, "Reap", "Instant", vtcReapOracle, "{1}{G}")
	return g, me, g.Seats[1], spell
}

func vtcReapRefs(opp uuid.UUID, cards ...uuid.UUID) []game.TargetRef {
	out := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp, Slot: 0}}
	for _, id := range cards {
		out = append(out, game.TargetRef{Kind: game.TargetCard, ID: id, Slot: 1})
	}
	return out
}

// CR 601.2b: X is the black permanents the targeted opponent controls as
// Reap is cast; two black permanents return up to two cards.
func TestReapReturnsUpToTheBlackPermanentsTheOpponentControls(t *testing.T) {
	g, me, opp, spell := vtcReapCast(t)
	black := game.Card{Name: "Black One", TypeLine: "Creature — Test", ManaCost: "{B}", Colors: []string{"B"}, Power: 1, Toughness: 1}
	effectstest.ApaPush(g, opp.ID, opp.ID, black)
	effectstest.ApaPush(g, opp.ID, opp.ID, black)
	effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("Not Black", "", 1, 1))
	a := effectstest.GraveCreature(me, "Mine A", "{1}")
	b := effectstest.GraveCreature(me, "Mine B", "{1}")
	c := effectstest.GraveCreature(me, "Mine C", "{1}")
	effectstest.FloatMana(t, g, me, "{G}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: vtcReapRefs(opp.ID, a, b, c), Strict: true}); err == nil {
		t.Fatal("three cards with two black permanents was accepted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: vtcReapRefs(opp.ID, a, b), Strict: true}); err != nil {
		t.Fatalf("two cards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("the two cards were not returned")
	}
	if me.Hand.Contains(c) {
		t.Error("the card not targeted was returned")
	}
}

// An opponent with no black permanents: X is 0, so no card may be
// targeted, and Reap is still castable for nothing.
func TestReapWithNoBlackPermanentsReturnsNothing(t *testing.T) {
	g, me, opp, spell := vtcReapCast(t)
	a := effectstest.GraveCreature(me, "Mine A", "{1}")
	effectstest.FloatMana(t, g, me, "{G}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: vtcReapRefs(opp.ID, a), Strict: true}); err == nil {
		t.Fatal("a card was targeted with X = 0")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: vtcReapRefs(opp.ID), Strict: true}); err != nil {
		t.Fatalf("cast with no cards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(a) {
		t.Error("a card came back")
	}
}

// The opponent is a target: Reap can't target its caster as "target
// opponent", and the cards are the caster's own graveyard's.
func TestReapTargetsAnOpponentAndYourGraveyard(t *testing.T) {
	g, me, opp, spell := vtcReapCast(t)
	black := game.Card{Name: "Black One", TypeLine: "Creature — Test", ManaCost: "{B}", Colors: []string{"B"}, Power: 1, Toughness: 1}
	effectstest.ApaPush(g, me.ID, me.ID, black)
	effectstest.ApaPush(g, opp.ID, opp.ID, black)
	theirs := effectstest.GraveCreature(opp, "Theirs", "{1}")
	mine := effectstest.GraveCreature(me, "Mine", "{1}")
	effectstest.FloatMana(t, g, me, "{G}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: vtcReapRefs(me.ID, mine), Strict: true}); err == nil {
		t.Fatal("the caster was targeted as an opponent")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: vtcReapRefs(opp.ID, theirs), Strict: true}); err == nil {
		t.Fatal("an opponent's graveyard card was targeted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: vtcReapRefs(opp.ID, mine), Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
}
