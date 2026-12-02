package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const killSuitCultistOracle = "52ddf96d-3d6a-439c-b486-d806cbc32d77"

func TestKillSuitCultistIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(killSuitCultistOracle)
	if !ok || spec.Name != "Kill-Suit Cultist" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// killSuitActivate puts a Cultist under the active seat and sacrifices it
// targeting `target`, resolving the ability.
func killSuitActivate(t *testing.T, g *game.Game, target uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	cultist := effectstest.PushCatalogPermanent(g, me.ID, "Kill-Suit Cultist", "Creature — Goblin Berserker", killSuitCultistOracle, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "B")
	if err := g.ActivateCatalogAbility(me.ID, cultist, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if _, on := effectstest.BattlefieldCard(g, cultist); on {
		t.Fatal("the Cultist was not sacrificed as the cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// The next damage to the creature is not dealt: it is destroyed instead.
// Later damage this turn to another creature is dealt as usual.
func TestKillSuitCultistDestroysInsteadOfTheNextDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.P2Tough(g, opp.ID, "Big")
	other := effectstest.P2Tough(g, opp.ID, "Other")
	src := effectstest.Pr7Creature(g, opp.ID, "Src", 1, "R")
	killSuitActivate(t, g, big)
	if _, on := effectstest.BattlefieldCard(g, big); !on {
		t.Fatal("the target died before any damage")
	}
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.P2Ping(t, g, src, big, 1)
	g.RunStateChecksForTest()
	if _, on := effectstest.BattlefieldCard(g, big); on {
		t.Error("the target survived the damage it would have been dealt")
	}
	if !opp.Graveyard.Contains(big) {
		t.Error("the target is not in its owner's graveyard")
	}
	effectstest.P2Ping(t, g, src, other, 1)
	if got := effectstest.DamageMarkedOn(g, other); got != 1 {
		t.Errorf("another creature has %d damage, want 1", got)
	}
	if effectstest.LifeOf(g, opp.ID) != life {
		t.Error("life changed")
	}
}

// Damage that can't be prevented is replaced all the same: it is not a
// prevention effect (CR 615.12 reads prevention effects only).
func TestKillSuitCultistReplacesUnpreventableDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.P2Tough(g, opp.ID, "Big")
	src := effectstest.Pr7Creature(g, opp.ID, "Src", 1, "R")
	killSuitActivate(t, g, big)
	effectstest.Pr8Unpreventable(t, g, src, big, 2)
	if _, on := effectstest.BattlefieldCard(g, big); on {
		t.Error("unpreventable damage was dealt instead of destroying the creature")
	}
}

// Only the next time: once spent, the creature takes damage normally.
func TestKillSuitCultistIsOneShot(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	first := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "First", TypeLine: "Creature — Golem", Power: 1, Toughness: 20,
		Keywords: []string{"indestructible"}, Owner: opp.ID, Controller: opp.ID,
	})
	src := effectstest.Pr7Creature(g, me.ID, "Src", 1, "R")
	killSuitActivate(t, g, first)
	// Indestructible: the destruction does nothing, and the damage was
	// still not dealt (it was replaced).
	effectstest.P2Ping(t, g, src, first, 3)
	g.RunStateChecksForTest()
	if _, on := effectstest.BattlefieldCard(g, first); !on {
		t.Fatal("an indestructible creature left the battlefield")
	}
	if got := effectstest.DamageMarkedOn(g, first); got != 0 {
		t.Errorf("the replaced damage was dealt: %d", got)
	}
	effectstest.P2Ping(t, g, src, first, 3)
	if got := effectstest.DamageMarkedOn(g, first); got != 3 {
		t.Errorf("the second hit dealt %d, want 3: the replacement is spent", got)
	}
}

// The ability can't target a player or a noncreature.
func TestKillSuitCultistTargetsCreaturesOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	cultist := effectstest.PushCatalogPermanent(g, me.ID, "Kill-Suit Cultist", "Creature — Goblin Berserker", killSuitCultistOracle, false)
	land := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaMana(me, "B")
	if err := g.ActivateCatalogAbility(me.ID, cultist, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: land}}}); err == nil {
		t.Error("targeted a land")
	}
}
