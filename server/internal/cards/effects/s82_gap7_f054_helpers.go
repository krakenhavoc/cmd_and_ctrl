package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f054_helpers.go — shared shapes of the GAP7 batch f054 cards
// (#6479). A file of its own, so concurrent batches never collide.

const (
	commandTowerOracleID      = "0895c9b7-ae7d-4bb3-af17-3b75deb50a25"
	commandMineOracleID       = "0765d1f4-b7a2-4215-842a-6eeeefab2da0"
	commandPowerPlantOracleID = "d01f1b05-33c2-4143-9b02-c13ea931ab01"
)

// youControlOracle reports whether `you` control a permanent with that oracle
// ID: a card or a copy of it.
func youControlOracle(g *game.Game, you uuid.UUID, oracleID string) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.OracleID == oracleID {
			return true
		}
	}
	return false
}

// CommandMineProduced is Command Mine's output: one mana of any color in the
// commander's color identity, or two when its controller controls a Command
// Tower and a Command Power Plant. Each mana is its own pick (CR 106.1b: "of
// any color" names no one color).
func CommandMineProduced(g *game.Game, controller, _ uuid.UUID) string {
	const slot = "{W|U|B|R|G}"
	if youControlOracle(g, controller, commandTowerOracleID) && youControlOracle(g, controller, commandPowerPlantOracleID) {
		return slot + slot
	}
	return slot
}

// CommandPowerPlantProduced is Command Power Plant's own output, Command
// Mine's with the Power Plant and Tower swapped.
func CommandPowerPlantProduced(g *game.Game, controller, _ uuid.UUID) string {
	const slot = "{W|U|B|R|G}"
	if youControlOracle(g, controller, commandTowerOracleID) && youControlOracle(g, controller, commandMineOracleID) {
		return slot + slot
	}
	return slot
}

// CommandTowerGrantedProduced is the ability Command Power Plant gives
// Command Towers: three mana of any color in the commander's color identity
// while its controller controls a Command Mine and a Command Power Plant, and
// nothing otherwise.
func CommandTowerGrantedProduced(g *game.Game, controller, _ uuid.UUID) string {
	if youControlOracle(g, controller, commandMineOracleID) && youControlOracle(g, controller, commandPowerPlantOracleID) {
		return "{W|U|B|R|G}{W|U|B|R|G}{W|U|B|R|G}"
	}
	return ""
}

// CommandTowersYouControl is the recipient set of Command Power Plant's grant.
func CommandTowersYouControl(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.Controller == source.Controller && target.OracleID == commandTowerOracleID
}
