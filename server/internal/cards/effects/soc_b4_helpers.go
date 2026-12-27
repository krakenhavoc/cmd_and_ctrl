package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// soc_b4_helpers.go — shared bodies for the fourth Secrets of
// Strixhaven Commander batch (#4834).

// socB4ThisBecomesPrepared is "this creature becomes prepared" as a
// trigger's effect (CR 722.3a): the permanent the ability came from,
// which BecomePrepared leaves alone when it has left the battlefield
// or is already prepared.
func SocB4ThisBecomesPrepared(g *game.Game, item *game.StackItem) error {
	return BecomePrepared{Target: item.SourceCardID}.Apply(NewContext(g, item))
}

// socB4TriggeringSpellManaValue is TriggeringSpellManaValue under the name
// the first last-known readers used (#4834). The two read alike since #8897.
func SocB4TriggeringSpellManaValue(g *game.Game, item *game.StackItem) int {
	return TriggeringSpellManaValue(g, item)
}
