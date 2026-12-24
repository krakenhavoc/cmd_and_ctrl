package testsa

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7585: the face-down offer lists what the card's turned-face-up trigger
// could target now. Ainok Survivalist's destroys an artifact or
// enchantment an opponent controls, so its controller's own artifact and
// an opponent's creature are not listed.
func TestAinokSurvivalistFaceDownOfferListsItsFlipTargets(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: "Ainok Survivalist", TypeLine: "Creature — Dog Shaman", ManaCost: "{1}{G}",
			OracleID: "7a5dae5f-29ab-4996-b236-c754de8769bc", Power: 2, Toughness: 1,
			Owner: me.ID, Controller: me.ID, KnownBy: map[uuid.UUID]bool{me.ID: true},
		})
	})
	effectstest.FloatMana(t, g, me, "{G}{G}{G}")
	offer := func() []string {
		t.Helper()
		for _, s := range protocol.ViewOfGameFor(g, me.ID.String()).Seats {
			for _, c := range s.Hand.Cards {
				if c.InstanceID != id.String() {
					continue
				}
				for _, ac := range c.AlternativeCosts {
					if ac.Key == "megamorph" {
						return ac.TurnedUpTargets
					}
				}
			}
		}
		t.Fatal("no megamorph offer in its controller's view")
		return nil
	}
	effectstest.SeedPermanent(g, me.ID, "Own Rock", "Artifact")
	effectstest.SeedBear(g, opp.ID)
	if got := offer(); len(got) != 0 {
		t.Errorf("with nothing to destroy: turned_up_targets = %v, want none", got)
	}
	rock := effectstest.SeedPermanent(g, opp.ID, "Mind Stone", "Artifact")
	if got := offer(); !slices.Equal(got, []string{rock.String()}) {
		t.Errorf("turned_up_targets = %v, want the opponent's %s", got, rock)
	}
}
