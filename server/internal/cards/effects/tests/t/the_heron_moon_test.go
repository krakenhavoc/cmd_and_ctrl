package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const theHeronMoonOracle = "4e7d4fdb-ff80-4192-a78c-78c8bce8c955"

func heronMoonTable(t *testing.T, release int) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	moon := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: moon, Name: "The Heron Moon", TypeLine: "Legendary Land", OracleID: theHeronMoonOracle,
		Owner: me.ID, Controller: me.ID, Counters: map[string]int{"release": release},
	})
	return g, me, opp, moon
}

// heronExileFromGraveyard puts a card `owner` owns into their graveyard and
// exiles it from there.
func heronExileFromGraveyard(t *testing.T, g *game.Game, owner *game.Player) {
	t.Helper()
	id := uuid.New()
	owner.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Old Card", TypeLine: "Sorcery", Owner: owner.ID, Controller: owner.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: owner.ID}, game.ZoneRef{Kind: game.ZoneExile}, id); err != nil {
		t.Fatalf("exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func heronRelease(t *testing.T, g *game.Game, moon uuid.UUID) int {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, moon)
	if !ok {
		return -1
	}
	return c.Counters["release"]
}

func TestTheHeronMoonCountsOnlyOpponentsCards(t *testing.T) {
	g, me, opp, moon := heronMoonTable(t, 0)
	heronExileFromGraveyard(t, g, me)
	if n := heronRelease(t, g, moon); n != 0 {
		t.Errorf("my own card put a release counter on: %d", n)
	}
	heronExileFromGraveyard(t, g, opp)
	if n := heronRelease(t, g, moon); n != 1 {
		t.Errorf("release counters %d after an opponent's card was exiled, want 1", n)
	}
}

func TestTheHeronMoonExilesTheBottomOfAnOpponentsLibrary(t *testing.T) {
	g, me, opp, moon := heronMoonTable(t, 0)
	bottom := uuid.New()
	opp.Library.PushBottom(game.Card{InstanceID: bottom, Name: "Bottom", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Top", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	effectstest.RavB2MustActivate(t, g, me.ID, moon, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}, "C")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bottom) {
		t.Fatal("the bottom card was not exiled")
	}
	if n := heronRelease(t, g, moon); n != 1 {
		t.Errorf("release counters %d, want 1", n)
	}
	if err := effectstest.RavB2Activate(t, g, me.ID, moon, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}},
	}, "C"); err == nil {
		t.Error("targeted myself")
	}
}

// The thirteenth counter sacrifices it, and its controller must cast a copy
// of Emrakul, the Promised End for free as the trigger resolves.
func TestTheHeronMoonReleasesEmrakul(t *testing.T) {
	prev := game.OutsideCollection
	emrakul := effectstest.DbCard("Emrakul, the Promised End", "Legendary Creature — Eldrazi", effectstest.OracleByName("Emrakul, the Promised End"))
	emrakul.ManaCost, emrakul.Power, emrakul.Toughness = "{13}", 13, 13
	game.OutsideCollection = effectstest.TestCollection{Cards: []game.Card{emrakul}}
	t.Cleanup(func() { game.OutsideCollection = prev })

	g, me, opp, moon := heronMoonTable(t, 12)
	heronExileFromGraveyard(t, g, opp)
	if g.Battlefield.Contains(moon) || !me.Graveyard.Contains(moon) {
		t.Fatal("The Heron Moon was not sacrificed at thirteen counters")
	}
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil || len(offer.DiscardOptions) != 1 {
		t.Fatalf("no mandatory cast of the copy: %+v", offer)
	}
	copyID := offer.DiscardOptions[0]
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, copyID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the copy: %v", err)
	}
	if pick := effectstest.LatestPickTarget(g, me.ID); pick != nil {
		if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatalf("Emrakul's cast trigger target: %v", err)
		}
	}
	var onStack bool
	for _, c := range g.Stack.Cards {
		if c.InstanceID == copyID && c.Name == "Emrakul, the Promised End" {
			onStack = true
		}
	}
	if !onStack {
		t.Error("the copy of Emrakul is not on the stack")
	}
}
