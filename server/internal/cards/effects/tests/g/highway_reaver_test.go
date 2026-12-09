package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// highway_reaver_test.go — S82 GAP11 k003 (seam S11-03, #6479): a perpetually
// gained unearth priced at the card's mana cost, and "you may pay {0} rather
// than pay the unearth cost of the first unearth ability you activate each
// turn" at max speed.

const (
	k003HighwayReaverOracle = "7dc02e86-eb1a-4364-95b3-503b021cad30"
	k003BearsOracle         = "14c8f55d-d177-4c25-a931-ebeb9e6062a0"
)

func TestK003HighwayReaverIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(k003HighwayReaverOracle)
	if !ok || spec.Name != "Highway Reaver" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Highway Reaver: %+v, registered %v", spec, ok)
	}
}

func k003Reaver(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Highway Reaver", TypeLine: "Creature — Scorpion Dragon",
		OracleID: k003HighwayReaverOracle, ManaCost: "{2}{B}{R}", Power: 4, Toughness: 4, Owner: owner, Controller: owner,
	})
}

func k003GraveyardBears(p *game.Player) uuid.UUID {
	id := uuid.New()
	p.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Grizzly Bears", TypeLine: "Creature — Bear", OracleID: k003BearsOracle,
		ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
	return id
}

func k003HasUnearth(g *game.Game, id uuid.UUID) bool {
	var has bool
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(id)
		has = ok && game.HasUnearthForEffect(c)
	})
	return has
}

// The enters trigger targets a creature card without unearth (a printed
// unearth is refused), which then has unearth for its own mana cost: refused
// with no mana, paid with {1}{G}, and the creature returns with haste.
func TestK003HighwayReaverGivesUnearthAtItsManaCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bears := k003GraveyardBears(me)
	zombie := effectstest.PushCatalogGraveyardCard(me, "Dregscape Zombie", "Creature — Zombie", effectstest.DregscapeZombieOracle, 2, 1)
	if !k003HasUnearth(g, zombie) || k003HasUnearth(g, bears) {
		t.Fatal("printed unearth is not read, or the Bears already have it")
	}
	reaver := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: reaver, Name: "Highway Reaver", TypeLine: "Creature — Scorpion Dragon",
		OracleID: k003HighwayReaverOracle, ManaCost: "{2}{B}{R}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, reaver); err != nil {
		t.Fatalf("enter Highway Reaver: %v", err)
	}
	g.RunStateChecksForTest()
	for range 4 {
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			break
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the enters trigger")
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: zombie}); err == nil {
		t.Fatal("a creature card with unearth was a legal target")
	}
	effectstest.PickCard(t, g, me.ID, bears)
	effectstest.PassPriorityAroundTable(t, g)
	if !k003HasUnearth(g, bears) {
		t.Fatal("the Bears did not gain unearth")
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, bears, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("unearth was activated with no mana")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{G}"); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, bears, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("unearth for {1}{G}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bears) {
		t.Fatal("the unearthed Bears are not on the battlefield")
	}
	if !g.WasUnearthedForEffect(bears) {
		t.Error("the Bears are not marked unearthed")
	}
}

// At max speed the first unearth ability each turn has a {0} twin row; once
// one unearth ability is activated the twin is gone, and below max speed there
// is none.
func TestK003HighwayReaverMaxSpeedFirstUnearthIsFree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	k003Reaver(g, me.ID)
	first := effectstest.PushCatalogGraveyardCard(me, "Dregscape Zombie", "Creature — Zombie", effectstest.DregscapeZombieOracle, 2, 1)
	second := effectstest.PushCatalogGraveyardCard(me, "Dregscape Zombie", "Creature — Zombie", effectstest.DregscapeZombieOracle, 2, 1)
	twin := game.ActivateAbilityParams{Strict: true, Ref: game.AltEquipRefPrefix + "own:0"}

	g.SetSpeedForTest(me.ID, game.MaxSpeed-1)
	if err := g.ActivateCatalogAbility(me.ID, first, game.AltEquipIndexBase, twin); err == nil {
		t.Fatal("the {0} unearth was open below max speed")
	}
	g.SetSpeedForTest(me.ID, game.MaxSpeed)
	if err := g.ActivateCatalogAbility(me.ID, first, game.AltEquipIndexBase, twin); err != nil {
		t.Fatalf("the first unearth for {0} at max speed: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(first) {
		t.Fatal("the free unearth did not return the creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, second, game.AltEquipIndexBase, twin); err == nil {
		t.Fatal("a second unearth this turn was free")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}"); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, second, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the second unearth for its printed {B}: %v", err)
	}
}
