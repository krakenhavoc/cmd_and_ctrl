package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_ante_exchange_ownership_test.go — the S82 ante-exchange-ownership
// seam (#5458, ADR 0229): Timmerian Fiends, played from its catalog entry
// through the engine, with "may ante" always declined (#5724).
//
//	"{B}{B}{B}, Sacrifice this creature: The owner of target artifact may ante
//	 the top card of their library. If that player doesn't, exchange ownership
//	 of that artifact and Timmerian Fiends. Put the artifact card into your
//	 graveyard and Timmerian Fiends from anywhere into that player's
//	 graveyard. This change in ownership is permanent."

const seamFiends = "2d2fab27-8793-4212-a512-c4f0c8c55eeb"

func TestSeamTimmerianFiendsIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(seamFiends)
	if !ok || spec.Name != "Timmerian Fiends" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("%+v %v", spec, ok)
	}
}

func fiendsTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fiends := effectstest.GaPut(g, me.ID, "Timmerian Fiends", "Creature — Horror", seamFiends)
	relic := effectstest.GaPut(g, opp.ID, "Their Relic", "Artifact", "")
	effectstest.AdvanceToMain(t, g)
	return g, me, opp, fiends, relic
}

func fiendsOwner(z *game.Zone, id uuid.UUID) (uuid.UUID, bool) {
	for _, c := range z.Cards {
		if c.InstanceID == id {
			return c.Owner, true
		}
	}
	return uuid.Nil, false
}

func TestSeamTimmerianFiendsExchangesOwnershipOfTheArtifact(t *testing.T) {
	g, me, opp, fiends, relic := fiendsTable(t)
	effectstest.FillPoolColored(me, "B", 3)
	if err := g.ActivateCatalogAbility(me.ID, fiends, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: relic}},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	// The sacrifice is the cost: Fiends is in my graveyard already.
	if !me.Graveyard.Contains(fiends) {
		t.Fatal("Timmerian Fiends was not sacrificed as the cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if owner, ok := fiendsOwner(me.Graveyard, relic); !ok || owner != me.ID {
		t.Errorf("the artifact is not in my graveyard as mine (in %v, owner %v)", ok, owner)
	}
	if owner, ok := fiendsOwner(opp.Graveyard, fiends); !ok || owner != opp.ID {
		t.Errorf("Timmerian Fiends is not in the opponent's graveyard as theirs (in %v, owner %v)", ok, owner)
	}
}

func TestSeamTimmerianFiendsRefusals(t *testing.T) {
	g, me, opp, fiends, _ := fiendsTable(t)
	bear := effectstest.GaPut(g, opp.ID, "Their Bear", "Creature — Bear", "")
	effectstest.FillPoolColored(me, "B", 3)
	if err := g.ActivateCatalogAbility(me.ID, fiends, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}, Strict: true,
	}); err == nil {
		t.Error("a creature was targeted as an artifact")
	}
	g2, me2, _, fiends2, relic2 := fiendsTable(t)
	g2.WithWriteLock(func() { me2.ManaPool.EmptyPool() })
	effectstest.FillPoolColored(me2, "B", 2)
	if err := g2.ActivateCatalogAbility(me2.ID, fiends2, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: relic2}}, Strict: true,
	}); err == nil {
		t.Error("the ability was activated with {B}{B} for {B}{B}{B}")
	}
	if !me.Graveyard.Contains(fiends) && !g.Battlefield.Contains(fiends) {
		t.Error("a refused activation moved Timmerian Fiends")
	}
}
