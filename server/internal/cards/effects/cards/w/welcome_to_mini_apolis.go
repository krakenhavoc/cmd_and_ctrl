package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Welcome to Mini-apolis — Enchantment {3}{U}{U} (Unknown Event, S82 gap7 f080,
// #6479):
//
//	"Whenever an opponent casts a creature spell, create a token that's a copy
//	 of it, except it's 1/1."
//
// A cast trigger on an opponent's creature spell (a spell that is a creature as
// it sits on the stack). The token copies the spell's copiable values (CR 707.2,
// the spell's card as it was cast) and controls as the Mini-apolis's controller;
// the 1/1 is a copiable exception on the token (CR 707.9b), so a token copy of
// that token is 1/1 too. If the spell has already left the stack when the
// trigger resolves, the copy is made from the card's last known information
// (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5687b4de-e316-4a4b-bfa3-c3c21298215e",
		Name:         "Welcome to Mini-apolis",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !g.IsOpponent(source.Controller, ev.Actor) {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && spell.IsCreature()
			}, "Welcome to Mini-apolis — create a token that's a copy of the creature spell, except it's 1/1",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopy{
						Controller: item.Controller,
						Copy:       item.Trigger.Event.CardID,
						N:          1,
						Except: func(t *game.Card) {
							t.Power, t.Toughness = 1, 1
						},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
