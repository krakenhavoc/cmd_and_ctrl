package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const sachiGrant = "sachi-daughter-of-seshiro/mana"

// Sachi, Daughter of Seshiro — Legendary Creature — Snake Shaman {2}{G}{G}, 1/3
// (Champions of Kamigawa, #5603):
//
//	"Other Snake creatures you control get +0/+1.
//	 Shamans you control have "{T}: Add {G}{G}.""
//
// Seshiro's anthem row (Others, yours only) and a tribal grant of a
// tap-for-mana bundle; Sachi is a Shaman herself and so taps for {G}{G}.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0d7969b0-193b-4da0-a9eb-bd1c98016ee1",
		Name:         "Sachi, Daughter of Seshiro",
		Completeness: effects.CompletenessFull,
		Grants:       []effects.AbilityGrant{effects.TapForManaGrant(sachiGrant, "{G}{G}", "Add {G}{G}", "{T}: Add {G}{G}.")},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Snake"}, Others: true, YoursOnly: true}, 0, 1),
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Shaman"}, YoursOnly: true}, sachiGrant),
		},
	})
}
