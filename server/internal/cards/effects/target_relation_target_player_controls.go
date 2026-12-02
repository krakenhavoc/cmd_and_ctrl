package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ControlledByTargetPlayer is "target <permanents> that player controls",
// where that player is the earlier target player in `slot` (Yosei, the
// Morning Star's "target player skips their next untap step. Tap up to five
// target permanents that player controls"). Build the permanent clause with
// its count, then wrap it:
//
//	Clauses(
//	    TargetPlayer("target player"),
//	    ControlledByTargetPlayer(
//	        TargetPermanent("up to five target permanents that player controls").WithCount(0, 5), 0),
//	)
//
// Each pick must be controlled by the anchor as the ability is put on the
// stack (CR 601.2c) and is judged again on its own as it resolves (CR
// 608.2b): a permanent that changed controller is dropped and the rest stay.
func ControlledByTargetPlayer(spec *game.TargetSpec, slot int) *game.TargetSpec {
	spec.Relation = &game.TargetRelation{Slot: slot, Kind: game.TargetControlledByTargetPlayer}
	return spec
}

// checkTargetPlayerControlsRelation is Register's gate for
// ControlledByTargetPlayer, checkOpponentsControlRelation's rules: the anchor
// is a player-only clause, the dependent clause targets only permanents on
// the battlefield, and it carries no rule about its set of picks.
func checkTargetPlayerControlsRelation(name string, i int, anchor, clause *game.TargetClause) {
	if !anchor.Players || anchor.CardOK != nil || len(anchor.Zones) > 0 {
		panic(fmt.Sprintf("effects.Register: %q target clause %d is controlled by a target player, but clause %d is not a player-only clause", name, i, clause.Relation.Slot))
	}
	if clause.Players || len(clause.Zones) != 1 || clause.Zones[0] != game.ZoneBattlefield {
		panic(fmt.Sprintf("effects.Register: %q target clause %d is controlled by a target player, so it must target only permanents on the battlefield", name, i))
	}
	if clause.Different != nil || clause.Same != nil || clause.Total != nil || clause.Divide != nil {
		panic(fmt.Sprintf("effects.Register: %q target clause %d is controlled by a target player and cannot also carry a rule about its set of picks", name, i))
	}
}
