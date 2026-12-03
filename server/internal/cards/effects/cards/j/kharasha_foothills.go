package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kharasha Foothills — Plane — Mongseng (March of the Machine Commander, S82
// gap7 f002, #6479):
//
//	"Whenever a creature you control attacks a player, for each other
//	 opponent, you may create a token that's a copy of that creature, tapped
//	 and attacking that opponent. Exile those tokens at the beginning of the
//	 next end step.
//	 Whenever chaos ensues, you may sacrifice any number of creatures. If you
//	 do, Kharasha Foothills deals that much damage to target creature."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// first ability triggers once for each creature that player declares as an
// attacker against a player (not a planeswalker or a battle). As it resolves
// they are asked, for each of their opponents other than the attacked player,
// whether to make a copy attacking that opponent (a keyed yes/no each); the
// copies are made in one creation, tapped and attacking the named player
// (CR 508.4: they never "attacked", so they trigger nothing), and a delayed
// trigger exiles them at the beginning of the next end step. The copy reads
// the attacker's copiable values, or their last-known information (CR
// 707.2, 608.2h).
//
// The chaos ability (CR 311.7) targets a creature as it triggers; as it
// resolves the planar controller picks any number of creatures they control
// (none is the "may" declined), sacrifices them together, and the plane deals
// that much damage to the target. With its target gone it does not resolve
// and nothing is sacrificed (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "256770fe-c17d-45dd-bf05-36eeee240324",
		Name:         "Kharasha Foothills",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.F002CreatureYouControlAttacksAPlayer("Kharasha Foothills — for each other opponent, you may create a token copy of the attacker tapped and attacking them",
				effects.F002CopiesAttackingEachOtherOpponent("Kharasha Foothills")),
			effects.Targeting(effects.WheneverChaosEnsues("Kharasha Foothills — sacrifice any number of creatures; deal that much damage to target creature",
				effects.F002SacrificeCreaturesForDamageToTarget("Kharasha Foothills — sacrifice any number of creatures (it deals that much damage to the target)")),
				effects.TargetCreature("target creature")),
		},
	})
}
