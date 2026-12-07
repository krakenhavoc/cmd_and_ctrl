package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_36_helpers.go — helpers the S8-36 cards share (#6479).

// EntersOrFirstUpkeepAsYourCommander is the two conditions of a "When ~
// enters and at the beginning of the first upkeep in a game where it's your
// commander" trigger (The Highland Runner, The Gunky Runner): this
// permanent entered, or the game's first upkeep (the first turn's, whoever's
// it is) began while this card is its owner's commander in the command zone.
// The trigger watches EventETB and EventBeginUpkeep from the battlefield and
// the command zone.
func EntersOrFirstUpkeepAsYourCommander(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventETB:
		return Self(ev, source, lki, g) && g.Battlefield.Contains(source.InstanceID)
	case game.EventBeginUpkeep:
		if g.Turn.Seq != 1 || !source.IsCommander || source.Owner != source.Controller {
			return false
		}
		z := g.FindCardZoneForEffect(source.InstanceID)
		return z != nil && z.Kind == game.ZoneCommand
	}
	return false
}

// ShuffleGunkInto makes n Gunk token cards (DefineGunk) owned by `player`,
// shuffled into that player's library, for the effect in ctx.
func ShuffleGunkInto(ctx *Context, player uuid.UUID, n int) error {
	if n <= 0 || ctx.Game.PlayerByIDForEffect(player) == nil {
		return nil
	}
	names := make([]string, n)
	for i := range names {
		names[i] = GunkName
	}
	if _, err := ctx.Game.ConjureForEffect(game.ConjureSpec{
		Player:    player,
		By:        ctx.Controller(),
		Source:    ctx.Source(),
		Names:     names,
		Zone:      game.ZoneLibrary,
		TokenCard: true,
	}); err != nil {
		return err
	}
	return ctx.Game.ShuffleLibraryForEffect(player)
}
