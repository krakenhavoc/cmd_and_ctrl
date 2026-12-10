package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Prodigal Sorcerer Avatar — Vanguard (MTGO Vanguard, hand +0, life +5):
//
//	"At the beginning of your upkeep, look at the top card of your library.
//	 You may put that card into your graveyard."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232). The top card is looked at (only its owner sees it) and the
// choice to put it into the graveyard is a plain move, not a mill and not a
// surveil, so nothing that watches those fires (Bison Whistle's third
// sentence is the same instruction). An empty library does nothing. No
// simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0923e9cb-eb00-493f-8d96-3e8cbfcb92b0",
		Name:         "Prodigal Sorcerer Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Prodigal Sorcerer Avatar — look at the top card of your library; you may put it into your graveyard",
				func(g *game.Game, item *game.StackItem) error {
					looked := g.LookAtTopOfLibraryForEffect(item.Controller, 1)
					if len(looked) == 0 {
						return nil
					}
					name := "the top card"
					if c, ok := g.LookupCardForEffect(looked[0]); ok {
						name = c.Name
					}
					return effects.MayChoice{
						Player:   item.Controller,
						Question: "Prodigal Sorcerer Avatar — put " + name + " into your graveyard?",
						YesLabel: "Put it into your graveyard",
						NoLabel:  "Leave it on top",
						Then:     effects.BisonWhistleToGraveyard,
						Carry:    looked[:1],
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
