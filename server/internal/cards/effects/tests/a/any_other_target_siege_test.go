package testsa

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Any other target": the Siege the ability is on is not a legal choice,
// while another battle is.
func TestSiegeAnyOtherTargetLeavesOutTheSiege(t *testing.T) {
	for _, row := range []cards.Card{
		effectstest.SiegeRow(effects.InvasionOfTarkirOracleID, "Invasion of Tarkir", "Defiant Thundermaw", "{1}{R}", "5", "Creature — Dragon", "4", "4"),
		effectstest.SiegeRow("f1acb469-9d02-44e6-8c09-8b4157551b2c", "Invasion of Ulgrotha", "Grandmother Ravi Sengir", "{4}{B}", "5", "Legendary Creature — Vampire", "3", "3"),
	} {
		t.Run(row.Name, func(t *testing.T) {
			tb := newAtkPermTable(t)
			me := tb.s[0]
			siege := effectstest.ImportToHand(row, me)
			if err := tb.g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, siege); err != nil {
				t.Fatal(err)
			}
			effectstest.AnswerProtectorPrompt(t, tb.g, me.ID, tb.s[1].ID)
			effectstest.PassPriorityAroundTable(t, tb.g)
			pick := effectstest.LatestPickTarget(tb.g, me.ID)
			if pick == nil {
				t.Fatal("no target prompt")
			}
			if slices.Contains(pick.PickTargetCards, siege) {
				t.Error("the Siege itself is offered as a target")
			}
			if !slices.Contains(pick.PickTargetCards, tb.battle) {
				t.Error("another battle is not offered")
			}
		})
	}
}
