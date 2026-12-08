package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardsbl "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/bl"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// bobby_another_dwarf_test.go — S82 GAP9 seam S9-16 (#6479): a granted
// sneak over the hand, and "sneaks in".

func bobbyBoard(t *testing.T) (g *game.Game, me, opp *game.Player, attacker uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bobby, Another Dwarf", TypeLine: "Legendary Creature — Dwarf Warrior", ManaCost: "{2}{W}",
		OracleID: cardsbl.BobbyAnotherDwarfOracle, Owner: me.ID, Controller: me.ID, Power: 3, Toughness: 3,
	})
	attacker = effectstest.B12Creature(g, me.ID, "Sneaky Rat", "Creature — Rat", 1, 1)
	return g, me, opp, attacker
}

func bobbyHandCard(g *game.Game, p *game.Player, name, typeLine, cost string, power, toughness int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Power: power, Toughness: toughness,
			Owner: p.ID, Controller: p.ID, KnownBy: map[uuid.UUID]bool{p.ID: true},
		})
	})
	return id
}

func bobbyToBlockers(t *testing.T, g *game.Game, me, opp *game.Player, attacker uuid.UUID, mana string) {
	t.Helper()
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.FloatMana(t, g, me, mana)
}

func bobbySneak(g *game.Game, me *game.Player, card, returned uuid.UUID) error {
	return g.CastSpell(me.ID, card, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyGrantedSneak, AltCostIDs: []uuid.UUID{returned}})
}

func TestBobbyAnotherDwarfIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(cardsbl.BobbyAnotherDwarfOracle)
	if !ok {
		t.Fatal("Bobby, Another Dwarf is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %s, caveats %v", spec.Completeness, spec.Caveats)
	}
}

// A Dwarf creature card in hand is cast for {2} and an unblocked attacker
// in my declare blockers step, and enters tapped and attacking.
func TestBobbyGrantsSneakToADwarfCreatureCardInHand(t *testing.T) {
	g, me, opp, attacker := bobbyBoard(t)
	dwarf := bobbyHandCard(g, me, "Hill Dwarf", "Creature — Dwarf", "{4}{R}", 4, 4)
	bobbyToBlockers(t, g, me, opp, attacker, "{W}{W}")
	if err := bobbySneak(g, me, dwarf, attacker); err != nil {
		t.Fatalf("granted sneak: %v", err)
	}
	if !me.Hand.Contains(attacker) {
		t.Fatal("the unblocked attacker was not returned to hand")
	}
	effectstest.AssistCardSettle(t, g, me.ID, nil, true)
	c, ok := g.LookupCardForEffect(dwarf)
	if !ok || !g.Battlefield.Contains(dwarf) {
		t.Fatal("the Dwarf is not on the battlefield")
	}
	if !c.Tapped || c.AttackingTarget != opp.ID {
		t.Errorf("tapped=%v attacking=%s, want tapped and attacking %s", c.Tapped, c.AttackingTarget, opp.ID)
	}
}

// A creature card that is neither a Dwarf nor legendary gets no sneak, and
// the window is my declare blockers step only.
func TestBobbySneakReachesOnlyItsCardsAndItsWindow(t *testing.T) {
	g, me, opp, attacker := bobbyBoard(t)
	bear := bobbyHandCard(g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", 2, 2)
	legend := bobbyHandCard(g, me, "Some Legend", "Legendary Creature — Human", "{5}{W}", 5, 5)
	bobbyToBlockers(t, g, me, opp, attacker, "{W}{W}")
	if err := bobbySneak(g, me, bear, attacker); err == nil {
		t.Fatal("a Bear was cast with Bobby's sneak")
	}
	if err := bobbySneak(g, me, legend, attacker); err != nil {
		t.Fatalf("a legendary creature card: %v", err)
	}

	g2, me2, _, rat := bobbyBoard(t)
	dwarf := bobbyHandCard(g2, me2, "Hill Dwarf", "Creature — Dwarf", "{4}{R}", 4, 4)
	effectstest.AdvanceToMain(t, g2)
	effectstest.FloatMana(t, g2, me2, "{W}{W}")
	if err := bobbySneak(g2, me2, dwarf, rat); err == nil {
		t.Error("granted sneak was accepted in the main phase")
	}
}

// An Equipment sneaks in tapped, not attacking, and Bobby's trigger
// attaches it to the creature I choose. Cast for its mana cost, it does
// not sneak in.
func TestBobbyAttachesAnEquipmentThatSneaksIn(t *testing.T) {
	g, me, opp, attacker := bobbyBoard(t)
	other := effectstest.B12Creature(g, me.ID, "Other Rat", "Creature — Rat", 1, 1)
	sword := bobbyHandCard(g, me, "Plain Sword", "Artifact — Equipment", "{3}", 0, 0)
	bobbyToBlockers(t, g, me, opp, attacker, "{W}{W}")
	if err := bobbySneak(g, me, sword, attacker); err != nil {
		t.Fatalf("granted sneak of an Equipment: %v", err)
	}
	effectstest.AssistCardSettle(t, g, me.ID, nil, true)
	if n := effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: {other}}); n != 1 {
		t.Fatalf("%d creature picks, want 1", n)
	}
	effectstest.AssistCardSettle(t, g, me.ID, nil, true)
	c, ok := g.LookupCardForEffect(sword)
	if !ok || !g.Battlefield.Contains(sword) {
		t.Fatal("the Equipment is not on the battlefield")
	}
	if !c.Tapped || c.AttackingTarget != uuid.Nil {
		t.Errorf("Equipment tapped=%v attacking=%s, want tapped and not attacking", c.Tapped, c.AttackingTarget)
	}
	if c.AttachedTo.ID != other {
		t.Errorf("Equipment attached to %s, want %s", c.AttachedTo.ID, other)
	}
}

func TestBobbyIgnoresAnEquipmentCastForItsManaCost(t *testing.T) {
	g, me, _, _ := bobbyBoard(t)
	sword := bobbyHandCard(g, me, "Plain Sword", "Artifact — Equipment", "{3}", 0, 0)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, sword, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.AssistCardSettle(t, g, me.ID, nil, true)
	if n := effectstest.AnswerPermanentPicks(t, g, me.ID, nil); n != 0 {
		t.Errorf("%d creature picks for an Equipment that did not sneak in", n)
	}
	if c, _ := g.LookupCardForEffect(sword); c.AttachedTo.ID != uuid.Nil {
		t.Error("the Equipment was attached")
	}
}
