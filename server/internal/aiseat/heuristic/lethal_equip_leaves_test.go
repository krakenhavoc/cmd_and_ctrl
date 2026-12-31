package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_equip_leaves_test.go — #10434 (Config.KillEquipMoveUnhastes):
// seed 26123605 round 11 in small. Lightning Greaves is on an Elemental
// token made this turn; Tireless Provisioner, cast this turn, is sick
// beside it, and a Bloodghast can attack. The seat at 7 dies to the
// swing as it is; the seat at 9 would die only if the Provisioner
// joined it with the Elemental still attacking, which moving Greaves
// takes away.

func greavesLeavesBoard(madeThisTurn bool) protocol.GameView {
	elemental := creature(cardID(10), 0, "Elemental", 5, 5)
	elemental.Abilities = []string{"haste", "shroud"}
	elemental.SummoningSick = false
	prov := creature(cardID(11), 0, "Tireless Provisioner", 3, 2)
	prov.SummoningSick = true
	ghast := creature(cardID(12), 0, "Bloodghast", 2, 1)
	greaves := protocol.CardView{InstanceID: cardID(13), Name: "Lightning Greaves", TypeLine: "Artifact — Equipment",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		AttachedTo:         &protocol.TargetRefView{Kind: "card", ID: elemental.InstanceID},
		AbilityRows:        []protocol.AbilityRowView{{Kind: "static", Label: "Equipped creature has haste and shroud."}},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: "Equip {0}", Equip: true}},
		Purpose:            &protocol.PurposeView{EquipCost: "{0}"}}
	opts := []viewOpt{withBattlefield(append(mountains(2, 50), elemental, prov, ghast, greaves)...), withTurn(42, 0, "precombat_main"),
		withLog(protocol.LogEvent{Seq: 1, Kind: protocol.LogZone, Turn: 42, CardID: prov.InstanceID, OldZone: "stack", NewZone: "battlefield"})}
	if madeThisTurn {
		opts = append(opts, withLog(protocol.LogEvent{Seq: 2, Kind: protocol.LogToken, Turn: 42, CardID: elemental.InstanceID}))
	}
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(7)), newSeat(2, withLife(9))}, opts...)
}

func greavesLeavesMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0),
		activateMove(t, 0, cardID(13), "Lightning Greaves: Equip {0} targeting Tireless Provisioner", &legal.MoveCost{},
			map[string]string{"kind": "card", "id": cardID(11)}),
	}
}

func TestLethalLineDoesNotMoveGreavesOffTheCreatureItHastes(t *testing.T) {
	moves := greavesLeavesMoves(t)
	v := greavesLeavesBoard(true)
	// The equip may still be priced on its own (a once-a-turn move,
	// haste_equip_move.go); it is no lethal line.
	if i, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("chose %q (%s): moving Greaves leaves the Elemental sick, so the seat at 9 takes 5, not 10", moves[i].Label, why)
	}
	off := withoutConfig(func(c *heuristic.Config) { c.KillEquipMoveUnhastes = false })
	if i, why := decideOn(t, off, v, moves...); i != 1 || !strings.Contains(why, "lethal line") {
		t.Errorf("switch off: develop's line moves Greaves, got %q (%s)", moves[i].Label, why)
	}
}

// An Elemental that has been there since the turn began keeps attacking
// without Greaves, so the move is still the kill.
func TestLethalLineMovesGreavesOffACreatureThatCanAttackWithoutIt(t *testing.T) {
	moves := greavesLeavesMoves(t)
	if i, why := decideOn(t, heuristic.New(), greavesLeavesBoard(false), moves...); i != 1 || !strings.Contains(why, "lethal line") {
		t.Errorf("chose %q (%s), want the move onto the Provisioner for the kill at 9", moves[i].Label, why)
	}
}

func TestKillEquipMoveUnhastesIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().KillEquipMoveUnhastes || heuristic.BaselineConfig().KillEquipMoveUnhastes {
		t.Error("KillEquipMoveUnhastes should be on in DefaultConfig and off in BaselineConfig")
	}
}
