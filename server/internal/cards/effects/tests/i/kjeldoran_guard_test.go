package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const kjeldoranGuardOracle = "bd699cf8-56c7-4375-920e-8dd22c83a82c"

func TestKjeldoranGuardIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(kjeldoranGuardOracle)
	if !ok {
		t.Fatal("Kjeldoran Guard is not registered")
	}
	if spec.Name != "Kjeldoran Guard" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func kjeldoranGuardSnowLand(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "Snow-Covered Forest", "Basic Snow Land — Forest", "", 0, 0)
}

// CR 802.2: every opponent of the attacking player is a defending player during
// combat; CR 802.2a: the ability's controller chooses one of them. The Guard
// may be activated while at least one defending player controls no snow lands,
// and not while every one of them controls one (the attacking player's own
// lands never count).
func TestKjeldoranGuardNeedsADefendingPlayerWithNoSnowLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	guard := effectstest.B12Push(g, me.ID, "Kjeldoran Guard", "Creature — Human Soldier", kjeldoranGuardOracle, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	var lastSnow uuid.UUID
	for i := 1; i < 4; i++ {
		lastSnow = kjeldoranGuardSnowLand(g, g.Seats[i].ID)
	}
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, bear)
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}
	if err := g.ActivateCatalogAbility(me.ID, guard, 0, params); err == nil {
		t.Fatal("activated while every defending player controls a snow land")
	}
	// The player not being attacked is still a defending player (CR 802.2):
	// once they control no snow land the activator may choose them.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(lastSnow); err != nil {
			t.Fatal(err)
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, guard, 0, params); err != nil {
		t.Fatalf("activate with a defending player who controls no snow lands: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("the target is %d/%d, want 3/3", p, tough)
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, guard) {
		t.Error("the Guard was not sacrificed when its target left")
	}
}

// Outside the combat phase there is no defending player (CR 506.2, 802.2), so
// the ability can't be activated even with no snow land anywhere.
func TestKjeldoranGuardOnlyDuringCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	guard := effectstest.B12Push(g, me.ID, "Kjeldoran Guard", "Creature — Human Soldier", kjeldoranGuardOracle, 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, guard, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err == nil {
		t.Error("activated outside combat")
	}
}

// A defending player may activate their own Guard during an opponent's combat:
// "defending player" is still one of the attacking player's opponents, which
// may be the activator (CR 802.2a).
func TestKjeldoranGuardForTheDefendingSide(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active, def := g.Seats[0], g.Seats[1]
	atk := effectstest.B12Creature(g, active.ID, "Attacker", "Creature — Bear", 2, 2)
	guard := effectstest.B12Push(g, def.ID, "Kjeldoran Guard", "Creature — Human Soldier", kjeldoranGuardOracle, 1, 1)
	wall := effectstest.B12Creature(g, def.ID, "Wall", "Creature — Wall", 0, 4)
	kjeldoranGuardSnowLand(g, g.Seats[2].ID)
	kjeldoranGuardSnowLand(g, g.Seats[3].ID)
	effectstest.DeclareAttack(t, g, def.ID, atk)
	g.WithWriteLock(func() { g.Turn.PriorityHolder = 1 }) // the defender holds priority
	if err := g.ActivateCatalogAbility(def.ID, guard, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: wall}},
	}); err != nil {
		t.Fatalf("the defending player could not activate with no snow lands of their own: %v", err)
	}
}
