package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const landEquilibriumOracle = "a3711453-b17d-4b1c-b726-9b41f36d07ab"

// landEquilibriumTable puts Land Equilibrium under seat 0 with `mine`
// lands, and gives seat 1 `theirs` lands.
func landEquilibriumTable(t *testing.T, mine, theirs int) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedReplacementPermanent(g, landEquilibriumOracle, "Land Equilibrium", me.ID)
	effectstest.AcLands(g, me.ID, mine, "Island")
	effectstest.AcLands(g, opp.ID, theirs, "Forest")
	return g, me, opp
}

func landEquilibriumSacrificePrompt(g *game.Game, player uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceSacrifice && c.Chooser == player {
			return c
		}
	}
	return nil
}

// An opponent with as many lands plays one: it enters, and before anyone
// has priority that player sacrifices a land of their choice (CR 614.6).
func TestLandEquilibriumOpponentPlaysALandThenSacrificesOne(t *testing.T) {
	g, _, opp := landEquilibriumTable(t, 2, 2)
	land := effectstest.B34PlayLandAs(t, g, 1, "Mountain", "Basic Land — Mountain")
	if _, ok := effectstest.BattlefieldCard(g, land); !ok {
		t.Fatal("the played land did not enter")
	}
	p := landEquilibriumSacrificePrompt(g, opp.ID)
	if p == nil {
		t.Fatal("no sacrifice prompt after the opponent's land drop")
	}
	if len(g.Stack.Cards) != 0 {
		t.Errorf("%d stack items: the sacrifice is part of the entry, not a trigger", len(g.Stack.Cards))
	}
	if len(p.SacrificeOptions) != 3 {
		t.Errorf("%d lands offered, want all three of the opponent's (the new one included)", len(p.SacrificeOptions))
	}
	victim := p.SacrificeOptions[0]
	if victim == land {
		victim = p.SacrificeOptions[1]
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, victim); err != nil {
		t.Fatalf("ResolveSacrificeChoice: %v", err)
	}
	if !opp.Graveyard.Contains(victim) {
		t.Error("the chosen land is not in the graveyard")
	}
	if got := effectstest.B07LandsOnBattlefield(g, opp.ID); got != 2 {
		t.Errorf("opponent controls %d lands, want 2 (one in, one out)", got)
	}
}

// The land put onto the battlefield is theirs to sacrifice.
func TestLandEquilibriumTheEnteringLandMayBeSacrificed(t *testing.T) {
	g, _, opp := landEquilibriumTable(t, 1, 3)
	land := effectstest.B34PlayLandAs(t, g, 1, "Mountain", "Basic Land — Mountain")
	p := landEquilibriumSacrificePrompt(g, opp.ID)
	if p == nil {
		t.Fatal("no sacrifice prompt")
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, land); err != nil {
		t.Fatalf("ResolveSacrificeChoice: %v", err)
	}
	if !opp.Graveyard.Contains(land) {
		t.Error("the entering land was not sacrificed")
	}
}

// A land put onto the battlefield by an effect is replaced too.
func TestLandEquilibriumAppliesToALandPutByAnEffect(t *testing.T) {
	g, _, opp := landEquilibriumTable(t, 1, 1)
	land := effectstest.B34LandEntersByEffect(t, g, opp, "Swamp", "Basic Land — Swamp")
	if _, ok := effectstest.BattlefieldCard(g, land); !ok {
		t.Fatal("the land did not enter")
	}
	if landEquilibriumSacrificePrompt(g, opp.ID) == nil {
		t.Fatal("no sacrifice prompt after a land put onto the battlefield by an effect")
	}
}

// An opponent with fewer lands than Land Equilibrium's controller, read
// before the land arrives, puts theirs down freely.
func TestLandEquilibriumOpponentWithFewerLandsIsNotAsked(t *testing.T) {
	g, _, opp := landEquilibriumTable(t, 3, 2)
	land := effectstest.B34PlayLandAs(t, g, 1, "Mountain", "Basic Land — Mountain")
	if _, ok := effectstest.BattlefieldCard(g, land); !ok {
		t.Fatal("the land did not enter")
	}
	if c := landEquilibriumSacrificePrompt(g, opp.ID); c != nil {
		t.Fatal("an opponent with fewer lands was made to sacrifice one")
	}
}

// Its controller's own lands are not affected.
func TestLandEquilibriumLeavesItsControllersLandsAlone(t *testing.T) {
	g, me, _ := landEquilibriumTable(t, 2, 0)
	land := effectstest.B34PlayLandAs(t, g, 0, "Mountain", "Basic Land — Mountain")
	if _, ok := effectstest.BattlefieldCard(g, land); !ok {
		t.Fatal("the land did not enter")
	}
	if landEquilibriumSacrificePrompt(g, me.ID) != nil {
		t.Fatal("Land Equilibrium's controller was made to sacrifice a land")
	}
}

// A nonland is not a land of their choice (CR 701.21a, strict refusal).
func TestLandEquilibriumRefusesANonlandSacrifice(t *testing.T) {
	g, _, opp := landEquilibriumTable(t, 0, 0)
	bear := effectstest.SeedBear(g, opp.ID)
	land := effectstest.B34PlayLandAs(t, g, 1, "Mountain", "Basic Land — Mountain")
	p := landEquilibriumSacrificePrompt(g, opp.ID)
	if p == nil {
		t.Fatal("no sacrifice prompt")
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, bear); err == nil {
		t.Fatal("a creature was accepted as the land to sacrifice")
	}
	if _, ok := effectstest.BattlefieldCard(g, bear); !ok {
		t.Error("the refused creature left the battlefield")
	}
	if err := g.ResolveSacrificeChoice(p.ID, opp.ID, land); err != nil {
		t.Fatalf("ResolveSacrificeChoice: %v", err)
	}
}
