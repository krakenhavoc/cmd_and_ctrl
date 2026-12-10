package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Strixhaven-Lorwyn Rover (Unknown Event playtest card; S82 GAP9 h014,
// seam S9-07):
//
//	Before the game beings, choose a Strixhaven college and a Lorwyn
//	creature type (Elemental, Elf, Faerie, Giant, Goblin, Kithkin, Merfolk,
//	or Treefolk.)
//	This card has the color identity of the college chosen this way.
//	Whenever you cast an instant or sorcery spell that's both the chosen
//	college's colors or a creature spell of the chosen creature type, copy
//	it. You may choose new targets for the copy.
//
// The college and the type are the deck row's choice ("{choice: Lorehold,
// Kithkin}", deck/deck_choices.go), which also sets the card's colour
// identity for the deck checker and the game. "Both the chosen college's
// colors" is a spell that is each of the two (it may be more colours too).
// The copy is Double Vision's (CopyTheTriggeringSpellWithNewTargets); a
// copy of a creature spell resolves as a token (CR 707.10, 608.3f).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "db0c209c-f17e-4897-9989-05e17dbaf261",
		Name:         "The Strixhaven-Lorwyn Rover",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if ev.Kind != game.EventCast || ev.Actor != source.Controller {
						return false
					}
					spell, ok := g.LookupCardForEffect(ev.CardID)
					return ok && effects.RoverSpellMatches(spell, *source)
				},
				"The Strixhaven-Lorwyn Rover — copy that spell; you may choose new targets for the copy",
				effects.CopyTheTriggeringSpellWithNewTargets),
		},
	})
}
