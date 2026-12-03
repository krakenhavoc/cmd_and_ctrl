package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Perennial Gravewarden — Creature — Elf Warlock {B}{G}, 1/1 (Alchemy: Lorwyn
// Eclipsed, S82 GAP7 f122, #6479):
//
//	"Menace
//	 When this creature enters, it perpetually gets +1/+1.
//	 At the beginning of your end step, if a creature entered and a creature
//	 died this turn, return this card from your graveyard to the battlefield
//	 tapped."
//
// The enter trigger is a perpetual +1/+1 on the card (S7-04), so the card is
// 2/2 each time it comes back and bigger with every return. The end-step
// ability works from the graveyard (TriggeredAbility.Zones, CR 113.6, "your"
// is the owner as the card sits there) and has an intervening "if" (CR 603.4)
// that reads any creature, any controller, tokens included: one entered and
// one died this turn, checked as it triggers and again as it resolves. The
// return is the CR 603.6 entry, tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fc8c4819-5cec-4dab-ae2d-90964ec71ac9",
		Name:            "Perennial Gravewarden",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Perennial Gravewarden — this creature perpetually gets +1/+1",
				effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.ModifyPTMod(1, 1)}})),
			effects.InGraveyard(effects.On(game.EventBeginEndStep, effects.AllOf(effects.ByYou, effects.Gap7F122CreatureEnteredAndDiedWhen),
				"Perennial Gravewarden — return this card from your graveyard to the battlefield tapped",
				effects.Gap7F122IfCreatureEnteredAndDied(func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ReturnFromGraveyard{Target: ctx.Source(), Dest: game.ZoneBattlefield, Controller: ctx.Controller(), Tapped: true}.Apply(ctx)
				}))),
		},
	})
}
