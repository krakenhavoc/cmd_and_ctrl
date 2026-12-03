package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// GreatestPowerOnBattlefield reports whether the creature has the greatest
// power or is tied for greatest power among creatures on the battlefield
// (Strength-Testing Hammer). A creature that is no longer on the battlefield
// has no power to compare and so has not got the greatest.
func GreatestPowerOnBattlefield(g *game.Game, creature uuid.UUID) bool {
	mine, found := 0, false
	best := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if !c.IsCreature() {
			continue
		}
		p := c.CurrentPower()
		if c.InstanceID == creature {
			mine, found = p, true
		}
		if p > best {
			best = p
		}
	}
	return found && mine >= best
}

// DiceRolledThisTurnAtLeast is "as long as you've rolled N or more dice this
// turn" (The Space Family Goblinson): the dice `player` rolled since the turn
// began, one EventRollDie per kept die. An ignored roll never happened (CR
// 706.6) and so is not counted; a planar die is a die and is.
func DiceRolledThisTurnAtLeast(g *game.Game, player uuid.UUID, n int) bool {
	count := 0
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventRollDie && ev.Actor == player {
			count++
			if count >= n {
				return true
			}
		}
	}
	return false
}
