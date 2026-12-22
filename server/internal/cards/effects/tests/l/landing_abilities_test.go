package testsl

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestVraskaInHandListsHerLandingRemoval pins landing_abilities (#6715):
// the −2 with the creatures it could take, for her holder alone, and not
// the 0 or the −9.
func TestVraskaInHandListsHerLandingRemoval(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id, bear := uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: "Vraska, Betrayal's Sting", TypeLine: "Legendary Planeswalker — Vraska",
			ManaCost: "{4}{B}{B/P}", Colors: []string{"B"}, StartingLoyalty: 6,
			OracleID: "05d09c55-f551-4cb4-a8d2-4811dccc848d", Owner: me.ID, Controller: me.ID,
			KnownBy: map[uuid.UUID]bool{me.ID: true},
		})
		g.Battlefield.PushTop(game.Card{
			InstanceID: bear, Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
			Owner: opp.ID, Controller: opp.ID,
		})
	})
	inHand := func(viewer uuid.UUID) []protocol.LandingAbilityView {
		for _, c := range protocol.ViewOfGameFor(g, viewer.String()).Seats[0].Hand.Cards {
			if c.InstanceID == id.String() {
				return c.LandingAbilities
			}
		}
		return nil
	}
	got := inHand(me.ID)
	if len(got) != 1 {
		t.Fatalf("landing_abilities = %+v, want the −2 alone", got)
	}
	if a := got[0]; a.LoyaltyCost != -2 || !a.Exiles || a.Destroys || a.Damage != 0 || !slices.Contains(a.Targets, bear.String()) {
		t.Errorf("landing ability = %+v, want the −2 as an exile that can take the bear", a)
	}
	if other := inHand(opp.ID); len(other) != 0 {
		t.Errorf("an opponent sees %+v", other)
	}
}
