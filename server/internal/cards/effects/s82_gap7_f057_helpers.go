package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f057_helpers.go — shared shapes for the S82 gap7 batch f057 (#6479).

// ThisDealtCombatDamageToAPlayerPlaneswalkerOrBattle is "this creature deals
// combat damage to a player, planeswalker, or battle" (Farseeing Flockmate): the
// player or battle of ThisDealtCombatDamageToAPlayerOrBattle, or the planeswalker
// of ThisDealtCombatDamageToAPlayerOrPlaneswalker.
func ThisDealtCombatDamageToAPlayerPlaneswalkerOrBattle(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
	return ThisDealtCombatDamageToAPlayerOrBattle(ev, source, c, g) ||
		ThisDealtCombatDamageToAPlayerOrPlaneswalker(ev, source, c, g)
}
