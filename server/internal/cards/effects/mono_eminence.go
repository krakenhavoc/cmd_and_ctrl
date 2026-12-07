package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mono_eminence.go — "Mono Eminence", the Unknown Event commanders' ability word
// (S82 GAP7 seam S7-22, #6479): an ability that works while the card is a
// commander of a deck of one colour.

// DeckColorIdentityIs is "your deck's color identity is mono-<color>" (the
// Mono Eminence commanders): the combined colour identity of the commanders
// `player` owns (CR 903.4) is that one colour and no other. A player with no
// commander, or a commander whose identity is unknown, has no such deck.
func DeckColorIdentityIs(g *game.Game, player uuid.UUID, color string) bool {
	colors, known := g.CommanderIdentityColorsForEffect(player)
	return known && len(colors) == 1 && colors[0] == color
}

// MonoEminenceStatics is a Mono Eminence static: "If <this> is on the
// battlefield or in the command zone and your deck's color identity is
// mono-<color>, <the static>". The same static is declared twice, once for
// the battlefield (the default) and once for the command zone (CR 113.6,
// game/static_zones.go), each gated on the deck identity of the source's
// controller (its owner, in the command zone).
func MonoEminenceStatics(color string, label string, ab game.StaticAbility) []game.StaticAbility {
	inner := ab.AppliesTo
	ab.Label = label
	ab.AppliesTo = func(target *game.Card, g *game.Game, source *game.Card) bool {
		return DeckColorIdentityIs(g, source.Controller, color) && inner(target, g, source)
	}
	inCommandZone := ab
	inCommandZone.Zones = []game.ZoneKind{game.ZoneCommand}
	return []game.StaticAbility{ab, inCommandZone}
}
