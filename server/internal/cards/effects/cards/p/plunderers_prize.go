package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Plunderer's Prize — Sorcery {X}{U} (Alchemy: The Lost Caverns of Ixalan,
// S82 GAP8 g005, #6479):
//
//	"Seek a nonland artifact card with mana value X or less and put it onto
//	 the battlefield. If a card with mana value less than X is put onto the
//	 battlefield this way, this spell perpetually gains "This spell costs {1}
//	 more to cast," then return this spell to its owner's hand."
//
// Seek is S7-03's, with the card put onto the battlefield. The condition is
// read off the card that really entered (the tail is told the permanents that
// arrived), so a card a replacement kept off the battlefield does not count.
// The increase is S7-04's perpetual cost change on this spell's own card,
// which then goes to its owner's hand as it finishes resolving instead of the
// graveyard (game.ReturnResolvingSpellToHandForEffect). A copy is not a card
// and is not returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8266de7b-1105-41ed-977d-576d6634bc58",
		Name:         "Plunderer's Prize",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			ids := effects.SeekPick(ctx, ctx.Controller(), func(c game.Card) bool {
				return c.IsArtifact() && !c.IsLand() && c.ManaValue() <= x
			}, 1)
			if len(ids) == 0 {
				return nil
			}
			return ctx.Game.PutCardsFromLibraryOntoBattlefieldKeyedForEffect(ids, game.LibraryEntryOptions{Controller: ctx.Controller()},
				game.KeyedTail{Ref: plunderersPrizeEntered, Player: ctx.Controller(), Source: ctx.Source(), N: x})
		},
	})
}

var plunderersPrizeEntered = game.RegisterTail("plunderers-prize/entered", func(g *game.Game, o game.TailOutcome) error {
	lower := false
	for _, id := range o.IDs {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
			continue
		}
		if c, ok := g.LookupCardForEffect(id); ok && c.ManaValue() < o.Tail.N {
			lower = true
		}
	}
	if !lower {
		return nil
	}
	if err := g.PerpetuallyModifyForEffect(o.Tail.Source, "Plunderer's Prize", game.PerpetualCostMoreMod(1)); err != nil {
		return err
	}
	g.ReturnResolvingSpellToHandForEffect(o.Tail.Source)
	return nil
})
