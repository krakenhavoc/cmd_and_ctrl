package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_01_helpers.go — S82 seam S11-01 (#6479), borrowed statics,
// keywords and triggers: the shapes its cards share.

// HasTextBoxOfCardsExiledWithThis is "This creature has the text box of
// each card exiled with this creature in addition to its own"
// (Do-It-Yourself Seraph): a layer-6 static on the permanent itself whose
// lenders are the cards in exile linked to this OBJECT (CR 607.2a,
// ExiledWithLenders), each given whole by game.GiveTextBoxOf. It declares
// DependsOnExile, so the grant is re-read when a linked card leaves exile.
func HasTextBoxOfCardsExiledWithThis(label string) game.StaticAbility {
	lenders := ExiledWithLenders(func(*game.Game, *game.Card, game.Card) bool { return true })
	return game.StaticAbility{
		Label:          label,
		Layer:          game.Layer6Ability,
		AppliesTo:      SelfOnly,
		DependsOnExile: true,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			for _, l := range lenders(g, source) {
				game.GiveTextBoxOf(c, l, source)
			}
		},
	}
}

// SearchLibraryForArtifactExileLinked is "you may search your library for
// an artifact card, exile it, then shuffle", the exile linked to the
// resolving item's source OBJECT (CR 607.2a), so an ability of that object
// reading "cards exiled with this creature" finds it (Hoarding Dragon's
// shape, for an attack trigger).
func SearchLibraryForArtifactExileLinked(reason string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ref, ok := g.SourceObjectForEffect(item)
		if !ok {
			return nil
		}
		return SearchLibrary{
			Player:    item.Controller,
			Predicate: func(c game.Card) bool { return c.IsArtifact() },
			Dest:      game.ZoneExile,
			Limit:     1,
			Optional:  true,
			Shuffle:   true,
			LinkTo:    game.PermissionCardRef(ref),
			Reason:    reason,
		}.Apply(NewContext(g, item))
	}
}
