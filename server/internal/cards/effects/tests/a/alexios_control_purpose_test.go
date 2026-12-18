package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6924: Alexios declares that its control passes on each upkeep.
func TestAlexiosDeclaresItsControlPassesEachUpkeep(t *testing.T) {
	if !game.CardPurposeOf(game.Card{OracleID: "81c6c4f0-81ad-463c-a42b-60a73e6d70f3"}).ControlPassesEachUpkeep {
		t.Error("Alexios, Deimos of Kosmos does not declare ControlPassesEachUpkeep")
	}
}
