package legal_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #6091: Djinn of Wishes' "you may play that card without paying its mana
// cost. If you don't, exile it." asks under the exile forms of the
// library-top keywords. The enumerator answers them as it answers the hand
// forms: a land offer (play_or_exile) is a "play it", and a combined offer
// (play_or_free_or_exile) takes a land play of each land face.

const oracleTopWisher = "test-6091-top-wisher"

func init() {
	effects.Register(effects.Spec{
		OracleID: oracleTopWisher,
		Name:     "Test Top Wisher",
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Reveal the top card of your library. You may play that card without paying its mana cost. If you don't, exile it.",
			Cost:  effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return g.OfferFreePlayFromTopOrHandForEffect(game.FreePlayFromTop{
					Player: item.Controller, Source: item.SourceCardID, SourceName: "Test Top Wisher",
					MaxManaValue: 1 << 20, Land: true, Reveal: true, DeclineToExile: true,
				})
			},
		}},
	})
}

// wishOver reveals top with the wisher and returns the prompt it asks.
func wishOver(t *testing.T, top game.Card) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := newTable(t)
	seat := g.Seats[g.Turn.ActiveSeat]
	clearHand(seat)
	advanceTo(t, g, game.StepPrecombatMain)
	seat.Library.Cards = nil
	top.Owner, top.Controller = seat.ID, seat.ID
	seat.Library.PushTop(top)
	wisher := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: wisher, Name: "Test Top Wisher", OracleID: oracleTopWisher,
		TypeLine: "Artifact", Owner: seat.ID, Controller: seat.ID})
	if err := g.ActivateCatalogAbility(seat.ID, wisher, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	var offer *game.PendingChoice
	for i := 0; i < 8 && offer == nil; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Chooser == seat.ID &&
				(c.Kind == game.PendingChoiceMayCast || c.Kind == game.PendingChoiceResolutionCast) {
				offer = c
			}
		}
		if offer == nil {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
	}
	if offer == nil {
		t.Fatal("the wisher never made its offer")
	}
	return g, seat, offer
}

func TestEnumeratorPlaysALandOfferedUnderPlayOrExile(t *testing.T) {
	g, seat, offer := wishOver(t, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"})
	if offer.Kind != game.PendingChoiceMayCast || offer.MayCastKeyword != game.MayCastKeywordPlayOrExile {
		t.Fatalf("offer %s under %q, want a may_cast under play_or_exile", offer.Kind, offer.MayCastKeyword)
	}
	var play, decline bool
	for _, m := range legal.EnumerateFor(g, seat.ID) {
		play = play || strings.HasSuffix(m.Label, ": play it")
		decline = decline || (m.AlwaysLegal && strings.HasSuffix(m.Label, ": don't play it"))
	}
	if !play || !decline {
		t.Errorf("play offered %v, decline offered %v", play, decline)
	}
}

func TestEnumeratorOffersLandPlaysUnderPlayOrFreeOrExile(t *testing.T) {
	top := game.Card{
		InstanceID: uuid.New(), Layout: game.LayoutModalDFC,
		Faces: []game.Face{
			{Name: "Test Dawn Pathway", TypeLine: "Land"},
			{Name: "Test Dusk Pathway", TypeLine: "Land"},
		},
	}
	top.SetFace(0)
	g, seat, offer := wishOver(t, top)
	if offer.Kind != game.PendingChoiceResolutionCast || offer.MayCastKeyword != game.MayCastKeywordPlayOrFreeOrExile {
		t.Fatalf("offer %s under %q, want a resolution_cast under play_or_free_or_exile", offer.Kind, offer.MayCastKeyword)
	}
	plays := 0
	for _, m := range legal.EnumerateFor(g, seat.ID) {
		if m.Kind == legal.KindLand && m.Source == top.InstanceID && m.ResolutionCast == offer.ID.String() {
			plays++
		}
	}
	if plays != 2 {
		t.Errorf("offered %d land plays, want one per face", plays)
	}
}
