package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const meanderedTowershellOracle = "4d4b4e51-2d50-4e7c-bb3a-d193c3a20a2d"

func TestMeanderedTowershellIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(meanderedTowershellOracle)
	if !ok {
		t.Fatal("Meandered Towershell is not registered")
	}
	if spec.Name != "Meandered Towershell" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func meanderedTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	aura := effectstest.PushCatalogPermanent(g, me.ID, "Meandered Towershell", "Enchantment — Aura", meanderedTowershellOracle, false)
	effectstest.AttachForTest(t, g, aura, bear)
	return g, me, opp, bear, aura
}

func meanderedOnBattlefield(g *game.Game, name string) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == name {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

// Islandwalk and the attack trigger: the creature and the Aura are exiled;
// on my next turn's declare attackers step the creature returns tapped and
// attacking and the Aura returns attached to it.
func TestMeanderedTowershellExilesBothAndReturnsThemTogether(t *testing.T) {
	g, me, opp, bear, aura := meanderedTable(t)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "islandwalk") {
		t.Error("the enchanted creature lacks islandwalk")
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) || !g.Exile.Contains(aura) {
		t.Fatalf("exiled: creature %v, Aura %v; want both", g.Exile.Contains(bear), g.Exile.Contains(aura))
	}
	for i := 0; i < 3; i++ {
		effectstest.EndTurn(t, g)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Exile.Contains(bear) || !g.Exile.Contains(aura) {
			t.Fatalf("returned on another player's turn %d", i+1)
		}
	}
	effectstest.EndTurn(t, g)
	effectstest.AssertTurnOf(t, g, 0, false, "my next turn")
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.PassPriorityAroundTable(t, g)
	pc := effectstest.LatestOptionPickFor(g, me.ID)
	if pc == nil {
		t.Fatal("no prompt for what it attacks")
	}
	if err := g.ResolveOptionPick(pc.ID, me.ID, 1); err != nil {
		t.Fatalf("ResolveOptionPick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := meanderedOnBattlefield(g, "Bear")
	if c == nil {
		t.Fatal("the creature did not return")
	}
	if !c.Tapped || c.AttackingTarget == uuid.Nil || c.Controller != me.ID {
		t.Errorf("returned tapped=%v attacking=%v controller=%v", c.Tapped, c.AttackingTarget, c.Controller)
	}
	a := meanderedOnBattlefield(g, "Meandered Towershell")
	if a == nil {
		t.Fatalf("the Aura did not return (in exile %v)", g.Exile.Contains(aura))
	}
	if a.AttachedTo.ID != c.InstanceID || a.Controller != me.ID {
		t.Errorf("Aura attached to %v (want %v), controller %v", a.AttachedTo.ID, c.InstanceID, a.Controller)
	}
}

// An Aura destroyed in response stays where it went; the creature still
// comes back alone.
func TestMeanderedTowershellWithoutTheAuraReturnsOnlyTheCreature(t *testing.T) {
	g, me, opp, bear, aura := meanderedTable(t)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, aura); err != nil {
		t.Fatalf("move the Aura: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) {
		t.Fatal("the creature was not exiled")
	}
	if g.Exile.Contains(aura) || !me.Graveyard.Contains(aura) {
		t.Error("an Aura that had left was exiled")
	}
}
