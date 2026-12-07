package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f255_helpers.go — "Cast a copy of one of the following cards chosen
// at random" (Tibalt the Chaotic, S82 #6479 batch f255).

// CastACopyOfOneOfAtRandom is the effect of "Cast a copy of one of the
// following cards chosen at random—A, B, C.": one of the names is drawn from
// the game's keyed pick stream, a copy of that card is made outside the game
// from the card database (CR 707.13) and its controller casts it during the
// resolution, paying its mana cost (CR 608.2g), and must if able
// (game.CastNamedCopyFromCollectionNowForEffect). Every name must be a card
// the catalog implements, or the copy could not be played.
func CastACopyOfOneOfAtRandom(sourceName string, names ...string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		name := g.ConjureRandomNameForEffect(item.Controller, item.SourceCardID, names)
		if name == "" {
			return nil
		}
		g.EmitEvent(game.Event{Kind: game.EventCardNameChosen, Actor: item.Controller, CardID: item.SourceCardID, Label: name})
		_, err := g.CastNamedCopyFromCollectionNowForEffect(item.Controller, item.SourceCardID, sourceName, name)
		return err
	}
}
