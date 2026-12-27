package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_warmonger_8579_test.go — #8579 (the trig84
// audit): Frontier Warmonger's "those creatures gain menace until end of
// turn" triggers once per declared attacker and was a closure, so two or
// three of its own triggers asked for an order (8480204 t10–t12, 8480207
// t12–t13, 8480208 t5–t8). It is now a Do step that writes only the
// attacker its event names (FootprintKeywordOnSubject on an attack).

func TestFrontierWarmongerDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Frontier Warmonger"))
	if len(rows) != 1 {
		t.Fatalf("%d triggered rows, want 1", len(rows))
	}
	if fp := rows[0].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintKeywordOnSubject {
		t.Fatalf("footprint %+v, want one keyword_on_subject", fp)
	}
}

// t8579Attack attacks the next seat with the given creatures, Frontier
// Warmonger at home, and returns the first order prompt with the stack
// settled.
func t8579Attack(t *testing.T, extra func(g *game.Game, me *game.Player) []uuid.UUID, vanilla int) (*game.Game, []uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Frontier Warmonger", "Creature — Human Warrior", effectstest.OracleByName("Frontier Warmonger"), false)
	var attackers []uuid.UUID
	for i := 0; i < vanilla; i++ {
		attackers = append(attackers, effectstest.B21Push(g, me.ID, "Footpad", "Creature — Human Rogue", "", 2, 2))
	}
	if extra != nil {
		attackers = append(attackers, extra(g, me)...)
	}
	effectstest.DeclareAttack(t, g, opp.ID, attackers...)
	return g, attackers, t8341Settle(t, g)
}

// Two and three of its own triggers, for different attackers, beside
// another attack trigger that touches none of them (Captain Lannery
// Storm's Treasure; the games had Ugin's Mastery and Nelly Borca there):
// no prompt, and every attacker has menace. Twins alone were never asked
// (one source, one label: the identical-batch skip).
func TestFrontierWarmongerTwinsBesideATreasureDoNotAsk(t *testing.T) {
	for _, n := range []int{1, 2} {
		g, attackers, first := t8579Attack(t, func(g *game.Game, me *game.Player) []uuid.UUID {
			return []uuid.UUID{effectstest.PushCatalogPermanent(g, me.ID, "Captain Lannery Storm", "Legendary Creature — Human Pirate", effectstest.OracleByName("Captain Lannery Storm"), false)}
		}, n)
		if first != nil {
			t.Fatalf("%d attackers: Frontier Warmonger's triggers asked: %q", n+1, first.TriggerOrderWhy)
		}
		for _, id := range attackers {
			if !effectstest.HasKeywordOf(g, id, "menace") {
				t.Errorf("%d attackers: an attacker has no menace", n+1)
			}
		}
		if got := effectstest.CountOnBattlefield(g, "Treasure", g.Seats[0].ID); got != 1 {
			t.Errorf("%d Treasures, want Lannery Storm's one", got)
		}
	}
}

// Beside an item that writes one of those attackers, Operations Officer's
// counter on itself, the batch still asks: both touch the Officer.
func TestFrontierWarmongerBesideTheAttackersOwnCounterStillAsks(t *testing.T) {
	_, _, first := t8579Attack(t, func(g *game.Game, me *game.Player) []uuid.UUID {
		return []uuid.UUID{effectstest.PushCatalogPermanent(g, me.ID, "Operations Officer", "Creature — Human Officer", effectstest.OracleByName("Operations Officer"), false)}
	}, 1)
	if first == nil {
		t.Fatal("Frontier Warmonger beside Operations Officer's counter did not ask")
	}
}

// Seed 8480208's "Something in play could change how these triggers
// resolve" named no card because the cause was a player static: Panoptic
// Projektor's "the next face-down creature spell you cast this turn costs
// {3} less to cast". Activated before combat, it no longer makes
// Warmonger's batch ask.
func TestFrontierWarmongerUnderPanopticProjektorsPromiseDoesNotAsk(t *testing.T) {
	_, attackers, first := t8579Attack(t, func(g *game.Game, me *game.Player) []uuid.UUID {
		effectstest.AdvanceToMain(t, g)
		proj := effectstest.PushCatalogPermanent(g, me.ID, "Panoptic Projektor", "Artifact", effectstest.OracleByName("Panoptic Projektor"), false)
		if err := g.ActivateCatalogAbility(me.ID, proj, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("tap Panoptic Projektor: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if len(me.Statics) != 1 || !me.Statics[0].NextSpell.Active {
			t.Fatalf("setup: statics %+v, want the one promise", me.Statics)
		}
		return []uuid.UUID{effectstest.PushCatalogPermanent(g, me.ID, "Captain Lannery Storm", "Legendary Creature — Human Pirate", effectstest.OracleByName("Captain Lannery Storm"), false)}
	}, 2)
	if first != nil {
		t.Fatalf("%d attackers under the promise asked: %q", len(attackers), first.TriggerOrderWhy)
	}
}
