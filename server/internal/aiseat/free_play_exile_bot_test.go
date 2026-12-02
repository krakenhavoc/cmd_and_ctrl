package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// free_play_exile_bot_test.go — #6091 through the real engine, the real
// enumerator and the real heuristic. Djinn of Wishes' "you may play that
// card without paying its mana cost. If you don't, exile it." asks under
// the exile forms of the library-top keywords. A decline loses the card, so
// the bot plays the land it is offered: alone (play_or_exile), or as one
// face of a pathway (play_or_free_or_exile).

const botTopWisherOracle = "test-6091-bot-top-wisher"

func init() {
	effects.Register(effects.Spec{
		OracleID: botTopWisherOracle,
		Name:     "Test Bot Top Wisher",
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Reveal the top card of your library. You may play that card without paying its mana cost. If you don't, exile it.",
			Cost:  effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return g.OfferFreePlayFromTopOrHandForEffect(game.FreePlayFromTop{
					Player: item.Controller, Source: item.SourceCardID, SourceName: "Test Bot Top Wisher",
					MaxManaValue: 1 << 20, Land: true, Reveal: true, DeclineToExile: true,
				})
			},
		}},
	})
}

func TestHeuristicSeatPlaysALandItWouldOtherwiseExile(t *testing.T) {
	pathway := game.Card{
		InstanceID: uuid.New(), Layout: game.LayoutModalDFC,
		Faces: []game.Face{
			{Name: "Test Dawn Pathway", TypeLine: "Land"},
			{Name: "Test Dusk Pathway", TypeLine: "Land"},
		},
	}
	pathway.SetFace(0)
	for _, tc := range []struct {
		name    string
		top     game.Card
		keyword string
	}{
		{"a land", game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"}, game.MayCastKeywordPlayOrExile},
		{"a pathway", pathway, game.MayCastKeywordPlayOrFreeOrExile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 60910)
			me := g.Seats[g.Turn.ActiveSeat]
			advanceToStep(t, g, game.StepPrecombatMain)
			me.Hand.Cards = nil
			me.Command.Cards = nil
			top := tc.top
			top.Owner, top.Controller = me.ID, me.ID
			me.Library.PushTop(top)
			wisher := uuid.New()
			g.Battlefield.PushTop(game.Card{InstanceID: wisher, Name: "Test Bot Top Wisher", OracleID: botTopWisherOracle,
				TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
			if err := g.ActivateCatalogAbility(me.ID, wisher, 0, game.ActivateAbilityParams{}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			for i := 0; i < 16 && !owesChoice(g, me.ID); i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatalf("PassPriority: %v", err)
				}
			}
			var offer *game.PendingChoice
			for _, c := range g.PendingChoices {
				if c != nil && c.Chooser == me.ID && c.MayCastKeyword != "" {
					offer = c
				}
			}
			if offer == nil || offer.MayCastKeyword != tc.keyword {
				t.Fatalf("offer = %+v, want one under %q", offer, tc.keyword)
			}
			taken := driveChoices(t, g, heuristic.New(), me.ID, 4)
			if len(taken) != 1 {
				t.Fatalf("answered the offer with %v", taken)
			}
			onField := false
			for _, c := range g.Battlefield.Cards {
				onField = onField || (c.InstanceID == top.InstanceID && c.IsLand())
			}
			if !onField {
				t.Errorf("the bot did not play the land (exiled %v) after %v", g.Exile.Contains(top.InstanceID), taken)
			}
		})
	}
}
