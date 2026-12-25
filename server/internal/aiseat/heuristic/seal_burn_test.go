package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// seal_burn_test.go is #7629's Config.SealsKeepForCreatures.

const sealRow = "Sacrifice this enchantment: It deals 2 damage to any target."

// sealAt is Seal of Fire in the bot's second main phase against a player at
// life, with moves for the face and, when target is set, a creature.
func sealAt(t *testing.T, life int, target *protocol.CardView, edit func(*protocol.CardView)) aiseat.Input {
	t.Helper()
	two := []protocol.TargetPurposeView{{Damage: 2}}
	seal := creature(cardID(1), 0, "Seal of Fire", 0, 0, func(c *protocol.CardView) {
		c.TypeLine = "Enchantment"
		c.ManaCost = "{R}"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Ref: "own:0", Label: sealRow, SacrificeSelf: true,
			TargetMode: "any", Purpose: &protocol.PurposeView{Targets: &two}}}
	})
	if edit != nil {
		edit(&seal)
	}
	board := []protocol.CardView{seal}
	moves := []legal.Move{passMove(0), activateMove(t, 0, seal.InstanceID, "burn the face", nil, playerTarget(1))}
	if target != nil {
		board = append(board, *target)
		moves = append(moves, activateMove(t, 0, seal.InstanceID, "burn the creature", nil,
			map[string]string{"kind": "card", "id": target.InstanceID}))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(life)), newSeat(2)},
		withBattlefield(board...), withTurn(1, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, moves...)
}

func TestASealWaitsForACreature(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.SealsKeepForCreatures = false })
	in := sealAt(t, 40, nil, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("at 40 life chose %q, want to keep the Seal", got)
	}
	if got := chose(t, in, decide(t, off, in)); got != "burn the face" {
		t.Errorf("with the switch off chose %q; the test no longer shows the face burn", got)
	}
	in = sealAt(t, 2, nil, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "burn the face" {
		t.Errorf("at 2 life chose %q, want the kill", got)
	}
	bear := creature(cardID(10), 1, "Devoted Druid", 3, 2)
	in = sealAt(t, 40, &bear, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "burn the creature" {
		t.Errorf("chose %q, want the creature the Seal kills", got)
	}
}
