package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kjeldoran Guard — Creature — Human Soldier {1}{W}, 1/1 (Ice Age, S82, #5636):
//
//	"{T}: Target creature gets +1/+1 until end of turn. When that creature
//	 leaves the battlefield this turn, sacrifice this creature. Activate only
//	 during combat and only if defending player controls no snow lands."
//
// Kjeldoran Elite Guard's body at +1/+1, with the defending-player condition:
// during combat every opponent of the attacking player is a defending player
// (CR 802.2) and the activator chooses one (CR 802.2a), so the ability may be
// activated while at least one of them controls no snow lands.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bd699cf8-56c7-4375-920e-8dd22c83a82c",
		Name:         "Kjeldoran Guard",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{T}: Target creature gets +1/+1 until end of turn. When that creature leaves the battlefield this turn, sacrifice this creature. Activate only during combat and only if defending player controls no snow lands.",
			Purpose:   effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1)),
			Cost:      effects.TapCost(),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.AllConditions(effects.OldB835DuringCombat(), effects.DefendingPlayerControlsNo(effects.MatchSnowLand)),
			Effect:    effects.OldB835TargetGetsThenSacrificeThisWhenItLeaves(1, 1, "Kjeldoran Guard — +1/+1"),
		}},
	})
}
