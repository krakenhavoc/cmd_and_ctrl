package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragonborn Immolator — Creature — Dragon Shaman {3}{R}, 2/4 (Alchemy:
// Baldur's Gate, S82 GAP7 f113, #6479):
//
//	"{2}{R}: This creature gets +1/+0 until end of turn.
//	 Gift of Tiamat — When this creature dies, if its power is greater than
//	 0, note its power. You get a one-time boon with "When you cast a
//	 creature spell, it perpetually gets +X/+0, where X is the noted
//	 number.""
//
// The power is the creature's last-known power as it died (CR 608.2h),
// checked as it dies and noted on the boon (Mephit's Enthusiasm's shape,
// game.CreateEmblemWithNumberForEffect); the boon's one trigger reads the
// number as it triggers and puts a perpetual +X/+0 on the creature spell's
// card (S7-04), then the boon is gone.
//
// No simplification.
func init() {
	const label = "Dragonborn Immolator — Gift of Tiamat: note its power; you get a one-time boon"
	die := effects.WhenThisDies(label, effects.Do(effects.Instruction(func(ctx *effects.Context) error {
		power := effects.PowerNowOrLastKnown(ctx.Game, ctx.Source())
		if power <= 0 {
			return nil
		}
		return ctx.Game.CreateEmblemWithNumberForEffect(ctx.Controller(), ctx.Source(), power)
	})))
	was := die.AppliesTo
	die.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return lki.Power > 0 && (was == nil || was(ev, source, lki, g))
	}
	effects.Register(effects.Spec{
		OracleID:     "3367fe73-1472-47c8-b5f4-c34164bb397c",
		Name:         "Dragonborn Immolator",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.SelfPumpRow("Dragonborn Immolator", "{2}{R}", 1, 0)},
		Triggered:    []game.TriggeredAbility{die},
		Emblem: &effects.EmblemSpec{
			Label: "Dragonborn Immolator boon",
			Text:  "When you cast a creature spell, it perpetually gets +X/+0, where X is the noted number.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.BoonCreatureSpellPerpetualPT("Dragonborn Immolator boon — that creature perpetually gets +X/+0", 0, 0, true),
			},
		},
	})
}
