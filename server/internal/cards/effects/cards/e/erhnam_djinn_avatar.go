package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Erhnam Djinn Avatar — Vanguard (MTGO Vanguard, hand +0, life +3):
//
//	"Whenever you cast a creature spell, create a 1/1 green Saproling
//	 creature token."
//
// A triggered ability of a vanguard, which triggers from its owner's
// command zone (CR 902.7, ADR 0232). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5bb2e22d-4d7f-40d7-acc4-8b7e6326549a",
		Name:         "Erhnam Djinn Avatar",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.CreatureSpellCastByYou(ev, source, g)
			}, "Erhnam Djinn Avatar — create a 1/1 Saproling", effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 green Saproling"), N: 1})),
				// #6696: what each such cast gives.
				game.Purpose{Fires: game.FiresYouCast, CastSpells: game.CastSpellsCreature, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		},
	})
}
