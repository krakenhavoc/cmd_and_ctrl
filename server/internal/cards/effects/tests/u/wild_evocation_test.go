package testsu

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal" // registers the "if able" probe
)

const (
	wildEvocationOracle   = "9cf1af53-ab9f-4cce-bdb5-2c13b805523d"
	evocationMurderOracle = "938b4e2c-88d9-4637-bc00-e228920c9a78"
)

func TestWildEvocationIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(wildEvocationOracle)
	if !ok {
		t.Fatal("Wild Evocation is not registered")
	}
	if spec.Name != "Wild Evocation" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// evocationScene puts Wild Evocation under seat 0 and makes `only` the one
// card in seat 1's hand, then runs to seat 1's upkeep and resolves the trigger.
func evocationScene(t *testing.T, only game.Card) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Wild Evocation", "Enchantment", wildEvocationOracle, 0, 0)
	only.Owner, only.Controller = opp.ID, opp.ID
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		opp.Hand.Cards = nil
		opp.Hand.PushTop(only)
	})
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	return g, opp
}

func TestWildEvocationPutsARevealedLandOntoTheBattlefield(t *testing.T) {
	land := game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain"}
	g, opp := evocationScene(t, land)
	c, ok := effectstest.BattlefieldCard(g, land.InstanceID)
	if !ok || c.Controller != opp.ID {
		t.Fatalf("the revealed land is not on the battlefield under that player (ok=%v)", ok)
	}
}

// CR 608.2g: the revealed nonland card must be cast, for free, from the hand.
func TestWildEvocationMustCastTheRevealedCard(t *testing.T) {
	bear := game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", OracleID: "14c8f55d-d177-4c25-a931-ebeb9e6062a0", Power: 2, Toughness: 2}
	g, opp := evocationScene(t, bear)
	c := effectstest.MustResolutionCastOffer(t, g, opp.ID, game.MayCastKeywordHandCast, bear.InstanceID)
	if !c.MustCast {
		t.Fatal("the offer is a may, not a must")
	}
	if err := g.ResolvePendingChoice(c.ID, opp.ID, nil); !errors.Is(err, game.ErrResolutionCastRequired) {
		t.Fatalf("declining a castable card: %v, want ErrResolutionCastRequired", err)
	}
	if err := effectstest.CastThroughResolutionCast(t, g, opp.ID, bear.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("the free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Grizzly Bears" && c.Controller == opp.ID {
			found = true
		}
	}
	if !found {
		t.Error("the cast creature is not on the battlefield under its caster")
	}
}

// "If able": a card with no legal cast stays in the hand.
func TestWildEvocationLeavesAnUncastableCardInHand(t *testing.T) {
	murder := game.Card{InstanceID: uuid.New(), Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: evocationMurderOracle}
	g, opp := evocationScene(t, murder)
	if c := effectstest.ResolutionCastOfferFor(g, opp.ID); c != nil {
		if err := g.ResolvePendingChoice(c.ID, opp.ID, nil); err != nil {
			t.Fatalf("declining a card with no legal cast: %v", err)
		}
	}
	if !opp.Hand.Contains(murder.InstanceID) {
		t.Error("the uncast card left the hand")
	}
}
