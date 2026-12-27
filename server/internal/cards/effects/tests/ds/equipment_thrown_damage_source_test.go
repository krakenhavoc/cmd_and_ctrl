package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// equipment_thrown_damage_source_test.go — "Equipped creature has "{T},
// Unattach <this>: It deals N damage to any target. Return <this> to its
// owner's hand."" (Toralf's Hammer, Razor Boomerang). By both cards'
// rulings the equipped creature is the source of the ability, and the
// Equipment is the source of the damage.

const (
	thrownToralfsHammer    = "fffcb71f-e802-436e-917d-eaa6607ab74f#1"
	thrownRazorBoomerang   = "f2649e48-4252-43f3-bd1e-c4c6fcb0aa3a"
	thrownLoxodonWarhammer = "dba35ac5-7ad3-488a-a006-6b9a1d54eea5"
	thrownBasiliskCollar   = "f5f4dd28-f4ae-4d39-b9b8-6ebfd63c93fe"
)

func thrownEquip(t *testing.T, g *game.Game, owner, host uuid.UUID, name, oracle string) uuid.UUID {
	t.Helper()
	id := effectstest.SeedEquipment(g, owner, name, oracle)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(id, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
			t.Fatalf("attach %s: %v", name, err)
		}
	})
	return id
}

func thrownActivate(t *testing.T, g *game.Game, me *game.Player, host uuid.UUID, target game.TargetRef) {
	t.Helper()
	if err := g.ActivateCatalogAbility(me.ID, host, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{target}}); err != nil {
		t.Fatalf("throw: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestToralfsHammerDealsTheDamageNotTheLifelinker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.SeedBear(g, me.ID)
	hammer := thrownEquip(t, g, me.ID, bear, "Toralf's Hammer", thrownToralfsHammer)
	thrownEquip(t, g, me.ID, bear, "Loxodon Warhammer", thrownLoxodonWarhammer)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{R}{R}")
	mine, theirs := me.Life, opp.Life
	thrownActivate(t, g, me, bear, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	if opp.Life != theirs-3 {
		t.Errorf("the opponent is at %d, want %d", opp.Life, theirs-3)
	}
	if me.Life != mine {
		t.Errorf("the creature's lifelink gained life: %d, want %d", me.Life, mine)
	}
	if !me.Hand.Contains(hammer) {
		t.Error("the Hammer did not return to its owner's hand")
	}
}

func TestRazorBoomerangDamageHasNoDeathtouchFromTheCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.SeedBear(g, me.ID)
	giant := effectstest.B12Creature(g, opp.ID, "Giant", "Creature — Giant", 6, 6)
	thrownEquip(t, g, me.ID, bear, "Razor Boomerang", thrownRazorBoomerang)
	thrownEquip(t, g, me.ID, bear, "Basilisk Collar", thrownBasiliskCollar)
	effectstest.AdvanceToMain(t, g)
	thrownActivate(t, g, me, bear, game.TargetRef{Kind: game.TargetCard, ID: giant})
	c, ok := effectstest.BattlefieldCard(g, giant)
	if !ok {
		t.Fatal("the creature's deathtouch destroyed a 6/6 dealt 1 damage by the Boomerang")
	}
	if c.DamageMarked != 1 {
		t.Errorf("the Giant has %d damage, want 1", c.DamageMarked)
	}
}
