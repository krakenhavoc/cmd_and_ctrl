package testsm

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// merseine_test.go — #5458 (S82): "This Aura enters with three net
// counters on it. Enchanted creature doesn't untap during its controller's
// untap step if this Aura has a net counter on it. Pay enchanted
// creature's mana cost: Remove a net counter from this Aura. Only the
// controller of the enchanted creature may activate this ability."

const merseineOracle = "b6b6e085-eef8-486d-9d66-1b7f1ee7d0dc"

func merseineHost(g *game.Game, owner uuid.UUID, cost string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Ogre", TypeLine: "Creature — Ogre", ManaCost: cost,
		Power: 3, Toughness: 3, Owner: owner, Controller: owner,
	})
}

// The clause it was skipped for: the enchanted creature's controller pays
// that creature's mana cost ({X} as 0, CR 107.3h) to remove a net counter;
// the Aura's controller may not.
func TestMerseinePaysTheEnchantedCreaturesManaCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ogre := merseineHost(g, opp.ID, "{X}{1}{R}")
	aura := effectstest.Enchant(t, g, "Merseine", merseineOracle, ogre)
	if got := effectstest.CounterCount(g, aura, "net"); got != 3 {
		t.Fatalf("Merseine entered with %d net counters, want 3", got)
	}
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("the Aura's controller activated it")
	}
	effectstest.FillPoolColored(opp, "R", 1)
	if err := g.ActivateCatalogAbility(opp.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("{1}{R} was paid with {R} alone")
	}
	if opp.ManaPool.Total() != 1 || effectstest.CounterCount(g, aura, "net") != 3 {
		t.Fatal("a refused activation paid something")
	}
	effectstest.FillPool(opp, 1)
	if err := g.ActivateCatalogAbility(opp.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the creature's controller pays {1}{R}: %v", err)
	}
	if opp.ManaPool.Total() != 0 {
		t.Errorf("opponent's pool = %v, want {1}{R} spent", opp.ManaPool)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, aura, "net"); got != 2 {
		t.Errorf("%d net counters, want 2", got)
	}
}

// A creature with no mana cost makes the cost unpayable (CR 118.6).
func TestMerseineOnACreatureWithNoManaCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	_, opp := g.Seats[0], g.Seats[1]
	token := merseineHost(g, opp.ID, "")
	aura := effectstest.Enchant(t, g, "Merseine", merseineOracle, token)
	effectstest.FillPool(opp, 3)
	if err := g.ActivateCatalogAbility(opp.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); !errors.Is(err, game.ErrUnpayableCost) {
		t.Errorf("err = %v, want ErrUnpayableCost", err)
	}
}

// The creature stays tapped through its controller's untap step while a
// net counter remains, and untaps once the last is gone.
func TestMerseineKeepsTheCreatureTappedWhileANetCounterRemains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	_, opp := g.Seats[0], g.Seats[1]
	ogre := merseineHost(g, opp.ID, "{1}")
	aura := effectstest.Enchant(t, g, "Merseine", merseineOracle, ogre)
	effectstest.TapForTest(t, g, ogre)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if !effectstest.B16Tapped(t, g, ogre) {
		t.Fatal("the Ogre untapped with three net counters on Merseine")
	}
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, aura).Counters["net"] = 0
	})
	effectstest.AdvanceToUpkeepOf(t, g, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if effectstest.B16Tapped(t, g, ogre) {
		t.Error("the Ogre stayed tapped with no net counter on Merseine")
	}
}
