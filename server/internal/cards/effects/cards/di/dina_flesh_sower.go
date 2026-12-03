package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dina, Flesh Sower — Legendary Creature — Dryad Cleric {G}{W}, 1/1 (Alchemy:
// Foundations, S82 GAP7 f123, #6479):
//
//	"Lifelink
//	 Whenever you gain life, Dina perpetually gets +1/+1.
//	 When Dina dies, choose a creature card in your hand. It perpetually gains
//	 trample and gets +X/+X, where X is Dina's power."
//
// Each life-gain event is one trigger and one more perpetual +1/+1 on the card
// (S7-04), so a Dina that comes back is bigger. X is Dina's last-known power
// as she died (CR 603.10a), floored at zero, carried on the prompt; the chosen
// card gains trample and +X/+X, both perpetual.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "48636afb-e17a-4c7d-9e03-5a689acd4263",
		Name:            "Dina, Flesh Sower",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouGainLife("Dina, Flesh Sower — Dina perpetually gets +1/+1",
				effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.ModifyPTMod(1, 1)}})),
			effects.EerieDiesWithPower("Dina, Flesh Sower — choose a creature card in your hand; it perpetually gains trample and gets +X/+X", nil, effects.Gap7F123DinaPick),
		},
	})
}
