package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pirk_heroic_captain_test.go — S82 GAP11 batch k018 (seam S11-14, owner
// answers Q29 (a) and Q30 (a)): Pirk makes a legendary Spacecraft token
// with station and "6+ | Flying, 2/2", names it with a closed choice, and
// draws a card whenever you fully station a Spacecraft.

const pirkOracle = "e8e2cd4d-c0b0-4a4f-bbc9-2d51c99ed5b7"

func pirkEnter(t *testing.T, g *game.Game, p *game.Player) uuid.UUID {
	t.Helper()
	id := effectstest.PushCatalogHandCard(p, "Pirk, Heroic Captain", "Legendary Creature — Human Pilot", pirkOracle)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	return id
}

func pirkSpacecraftTokens(g *game.Game, player uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == player && effects.IsToken(c) && c.HasSubtype("Spacecraft") {
				out = append(out, c.InstanceID)
			}
		}
	})
	return out
}

func pirkCharge(t *testing.T, g *game.Game, by, pirk, ship uuid.UUID, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Kind: game.StackItemActivated, Controller: by, Owner: by, SourceCardID: pirk})
		if err := (effects.AddCounter{Target: ship, Kind: game.CounterCharge, N: n}).Apply(ctx); err != nil {
			t.Fatalf("charge: %v", err)
		}
	})
	g.RunStateChecksForTest()
}

func TestPirkMakesANamedStationSpacecraftAndDrawsWhenYouFullyStationIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]

	pirk := pirkEnter(t, g, me)
	ships := pirkSpacecraftTokens(g, me.ID)
	if len(ships) != 1 {
		t.Fatalf("Pirk made %d Spacecraft tokens, want 1", len(ships))
	}
	ship := ships[0]
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || pick.PickOptions[0].Label != "A new name (Spacecraft 1)" {
		t.Fatalf("no naming prompt offering Spacecraft 1 first: %+v", pick)
	}
	offersPirk := false
	for _, o := range pick.PickOptions {
		offersPirk = offersPirk || o.Label == "Name it Pirk, Heroic Captain"
	}
	if !offersPirk {
		t.Error("the prompt does not offer the name of a legendary permanent you control")
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)

	c := pirkCard(t, g, ship)
	if c.Effective().Name != "Spacecraft 1" || !effects.IsLegendary(&c) || c.IsCreature() || !c.IsArtifact() {
		t.Fatalf("token is %q legendary=%v creature=%v; want the legendary noncreature artifact Spacecraft 1", c.Effective().Name, effects.IsLegendary(&c), c.IsCreature())
	}
	if game.HighestStationNumber(&c) != 6 {
		t.Errorf("the token's highest station number = %d, want 6", game.HighestStationNumber(&c))
	}

	handBefore := len(me.Hand.Cards)
	pirkCharge(t, g, me.ID, pirk, ship, 5)
	if len(g.StackMeta) != 0 {
		t.Fatal("five charge counters fully stationed the token")
	}
	pirkCharge(t, g, me.ID, pirk, ship, 1)
	c = pirkCard(t, g, ship)
	if !c.IsCreature() || c.CurrentPower() != 2 || c.CurrentToughness() != 2 || !game.HasKeyword(&c, "flying") {
		t.Errorf("at 6 the token is creature=%v %d/%d flying=%v; want a 2/2 flier", c.IsCreature(), c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "flying"))
	}
	if len(g.StackMeta) != 1 {
		t.Fatalf("stack after the sixth counter = %d items, want Pirk's draw trigger", len(g.StackMeta))
	}
	effectstest.ResolveTopOfStack(t, g)
	if got := len(me.Hand.Cards); got != handBefore+1 {
		t.Errorf("hand = %d, want %d: Pirk did not draw", got, handBefore+1)
	}
	// Past the number it is not fully stationed again.
	pirkCharge(t, g, me.ID, pirk, ship, 2)
	if len(g.StackMeta) != 0 {
		t.Error("more counters past the highest number fully stationed it again")
	}
	// An opponent who fully stations a Spacecraft does not draw you a
	// card.
	them := g.Seats[1]
	var other uuid.UUID
	g.WithWriteLock(func() {
		ids, err := g.CreateTokensForEffect(them.ID, game.Card{Name: "Spacecraft", TypeLine: "Token Legendary Artifact — Spacecraft", TokenKey: game.TokenKey("pirk-spacecraft")}, 1, game.TokenEntryOptions{})
		if err != nil || len(ids) != 1 {
			t.Fatalf("their token: %v", err)
		}
		other = ids[0]
	})
	pirkCharge(t, g, them.ID, pirk, other, 6)
	if len(g.StackMeta) != 0 {
		t.Error("an opponent fully stationing their Spacecraft triggered Pirk")
	}
}

func pirkCard(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	if !ok {
		t.Fatalf("card %s not found", id)
	}
	return c
}
