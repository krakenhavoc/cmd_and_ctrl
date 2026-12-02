package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Summoning Station — Artifact {7} (Fifth Dawn, #5604):
//
//	"{T}: Create a 2/2 colorless Pincher creature token.
//	 Whenever an artifact is put into a graveyard from the battlefield, you
//	 may untap this artifact."
//
// The untap is Blasting Station's optional one, over any artifact put into a
// graveyard from the battlefield (this Station included), read as it last
// stood (CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "01bba3b8-6372-437e-ab34-ae2c8105cd28",
		Name:         "Summoning Station",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Create a 2/2 colorless Pincher creature token.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1, CreatureTokens: 1},
			Cost:    effects.TapCost(),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 colorless Pincher"), N: 1}),
		}},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B23ArtifactPutIntoGraveyardFromBattlefield(ev, g)
			}, "Summoning Station — untap", effects.B33UntapSelf), "Summoning Station — untap it?"),
		},
	})
}
