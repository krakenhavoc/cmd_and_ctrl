package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Guildpact Greenwalker — Creature — Plant Rhino {2}{G}, 4/4 (Alchemy:
// Murders at Karlov Manor, S82 GAP8 g005, #6479):
//
//	"When Guildpact Greenwalker enters, you may choose a creature card in
//	 your hand. If you do, that card perpetually incorporates {1}{G} and gets
//	 +4/+4.
//	 Multicolored creatures you control have ward {2}."
//
// Incorporate is S8-01's: the symbols join the card's mana cost, so its mana
// value and colours follow (a blue creature card becomes green and blue, and
// so multicolored). The ward is Rith's granted ward, read off each creature's
// colours as they are now, so the Greenwalker itself has it while it is
// multicolored.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "345185bb-acab-4c25-9dfa-97cd59085825",
		Name:         "Guildpact Greenwalker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Guildpact Greenwalker — you may choose a creature card in your hand; it perpetually incorporates {1}{G} and gets +4/+4",
				effects.Gap7MayChooseInHand("choose-cards/guildpact-greenwalker-incorporate",
					"Guildpact Greenwalker — you may choose a creature card in your hand",
					effects.Gap7CreatureCard,
					effects.Gap7PerpetualMods("Guildpact Greenwalker", game.IncorporateMod("{1}{G}"), game.ModifyPTMod(4, 4)))),
			effects.WardGranted(effects.WardMana("{2}"), "Guildpact Greenwalker — multicolored creatures you control have ward {2}",
				func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Controller == source.Controller && target.IsCreature() && len(target.EffectiveColors()) >= 2
				}),
		},
	})
}
