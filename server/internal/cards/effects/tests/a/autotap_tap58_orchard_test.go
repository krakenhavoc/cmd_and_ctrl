package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap58_orchard_test.go — tap58, #8432. Forbidden Orchard's
// "Whenever you tap Forbidden Orchard for mana, target opponent creates a
// 1/1 colorless Spirit creature token" is the card's own Triggered row,
// and nothing on its mana ability told the planner, so the Orchard ranked
// as a plain any-colour land and went before an equally flexible Manalith
// whenever it came first on the board. Its mana ability now declares the
// trigger (TriggerActsOnOpponent) and the planner tiers it with Grove of
// the Burnwillows and Zhur-Taa Druid (tapSource.Table).

const (
	tap58ManalithOracle  = "bd9e416a-89b3-4912-be9b-49fce6a93dc9"
	tap58RiveteersOracle = "c756d786-9aff-4d2e-9c06-6ae01d5fca2e"
)

func tap58Orchard(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, me.ID, "Forbidden Orchard", "Land", effectstest.B06ForbiddenOrchardOracle, false)
}

func tap58Manalith(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, me.ID, "Manalith", "Artifact", tap58ManalithOracle, false)
}

func TestForbiddenOrchardDeclaresItsOpponentTrigger(t *testing.T) {
	rows := game.ManaAbilitiesForCard(game.Card{OracleID: effectstest.B06ForbiddenOrchardOracle})
	if len(rows) != 1 || !rows[0].TriggerActsOnOpponent || rows[0].Rider != nil {
		t.Fatalf("Forbidden Orchard = %+v, want one row declaring its opponent trigger and no rider", rows)
	}
	if rows := game.ManaAbilitiesForCard(game.Card{OracleID: tap58ManalithOracle}); len(rows) != 1 || rows[0].TriggerActsOnOpponent {
		t.Errorf("Manalith = %+v, want nothing declared", rows)
	}
}

// The issue's boards: the Orchard first on the board, beside a Manalith
// that makes the same five colours and gives nobody anything.
func TestForbiddenOrchardIsSpentAfterAManalith(t *testing.T) {
	for _, cost := range []string{"{1}", "{U}"} {
		t.Run(cost, func(t *testing.T) {
			g, me, _ := effectstest.SpendTable(t)
			orchard := tap58Orchard(g, me)
			manalith := tap58Manalith(g, me)
			spell := effectstest.HandSpell(me, "One-Drop", "Instant", cost)
			if err := autoCast(g, me, spell); err != nil {
				t.Fatalf("cast: %v", err)
			}
			if effectstest.IsTapped(g, orchard) || !effectstest.IsTapped(g, manalith) {
				t.Errorf("Orchard tapped %v, Manalith tapped %v; the Manalith should pay %s", effectstest.IsTapped(g, orchard), effectstest.IsTapped(g, manalith), cost)
			}
		})
	}
}

func TestForbiddenOrchardIsSpentAfterAManalithBesideAPlains(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	orchard := tap58Orchard(g, me)
	plains := effectstest.Basics(g, me, "Plains", 1)[0]
	manalith := tap58Manalith(g, me)
	spell := effectstest.HandSpell(me, "Two-Drop", "Sorcery", "{1}{W}")
	if err := autoCast(g, me, spell); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if effectstest.IsTapped(g, orchard) || !effectstest.IsTapped(g, plains) || !effectstest.IsTapped(g, manalith) {
		t.Errorf("Orchard %v, Plains %v, Manalith %v; the Plains and the Manalith should pay {1}{W}",
			effectstest.IsTapped(g, orchard), effectstest.IsTapped(g, plains), effectstest.IsTapped(g, manalith))
	}
}

// An activation's payment reads the same tier: Riveteers Initiate's
// {1}{B/G} takes the Swamp and the Manalith.
func TestForbiddenOrchardIsSpentAfterAManalithForAnAbility(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	orchard := tap58Orchard(g, me)
	swamp := effectstest.Basics(g, me, "Swamp", 1)[0]
	manalith := tap58Manalith(g, me)
	initiate := effectstest.PushCatalogPermanent(g, me.ID, "Riveteers Initiate", "Creature — Human Warrior", tap58RiveteersOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, initiate, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if effectstest.IsTapped(g, orchard) || !effectstest.IsTapped(g, swamp) || !effectstest.IsTapped(g, manalith) {
		t.Errorf("Orchard %v, Swamp %v, Manalith %v; the Swamp and the Manalith should pay {1}{B/G}",
			effectstest.IsTapped(g, orchard), effectstest.IsTapped(g, swamp), effectstest.IsTapped(g, manalith))
	}
}

// The guard: the Orchard is still a mana source. With only it and a
// Plains, a {G} is offered, the Orchard pays it, and its trigger goes on
// the stack for the Spirit as printed.
// (CR 603.3d: the controller picks its target as it goes on the stack.)
func TestForbiddenOrchardStillPaysWhenNothingElseCan(t *testing.T) {
	g, me, opp := effectstest.SpendTable(t)
	orchard := tap58Orchard(g, me)
	plains := effectstest.Basics(g, me, "Plains", 1)[0]
	spell := effectstest.HandSpell(me, "Green One-Drop", "Instant", "{G}")
	if !effectstest.CastMove(g, me.ID, spell) {
		t.Fatal("the enumerator does not offer a {G} spell the Orchard can pay for")
	}
	if err := autoCast(g, me, spell); err != nil {
		t.Fatalf("cast off the Orchard: %v", err)
	}
	if !effectstest.IsTapped(g, orchard) || effectstest.IsTapped(g, plains) {
		t.Errorf("Orchard tapped %v, Plains tapped %v; only the Orchard makes {G}", effectstest.IsTapped(g, orchard), effectstest.IsTapped(g, plains))
	}
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, opp.ID, "Spirit"); n != 1 {
		t.Errorf("the chosen opponent has %d Spirits after the automatic tap, want 1", n)
	}
}
