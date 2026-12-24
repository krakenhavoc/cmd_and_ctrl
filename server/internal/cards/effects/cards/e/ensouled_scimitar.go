package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ensouled Scimitar — Artifact — Equipment {3} (Fifth Dawn, #5604):
//
//	"{3}: This artifact becomes a 1/5 Spirit artifact creature with flying
//	 until end of turn. (Equipment that's a creature can't equip a
//	 creature.)
//	 Equipped creature gets +1/+5.
//	 Equip {2}"
//
// Haunted Plate Mail's animation, here still an Equipment (so CR 301.5c's
// state-based unattach applies while it is a creature) with flying until end
// of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "aa5865f5-aafc-4e46-995b-f005aeefde91",
		Name:         "Ensouled Scimitar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(1, 5)},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{3}: This artifact becomes a 1/5 Spirit artifact creature with flying until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
				Cost:    effects.ManaCost("{3}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					return effects.ScopedEffectFor{
						Target: item.SourceCardID,
						Mods: append([]game.Mod{
							game.AddTypesMod("Creature"),
							game.AddSubtypesMod(ctx.TextSubtypes("Spirit")...),
							game.AddKeywordsMod("flying"),
						}, game.SetBasePTMods(1, 5)...),
						Duration: effects.DurationUntilEndOfTurn(ctx),
						Label:    "Ensouled Scimitar — a 1/5 Spirit artifact creature with flying",
					}.Apply(ctx)
				},
			},
			effects.EquipAbility("{2}"),
		},
	})
}
