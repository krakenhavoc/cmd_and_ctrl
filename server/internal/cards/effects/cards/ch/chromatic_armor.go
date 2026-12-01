package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const chromaticArmorSleight = "sleight"

// Chromatic Armor — Enchantment — Aura {1}{W}{U} (Ice Age, #5636):
//
//	"Enchant creature
//	 As this Aura enters, choose a color.
//	 This Aura enters with a sleight counter on it.
//	 Prevent all damage that would be dealt to enchanted creature by
//	 sources of the last chosen color.
//	 {X}: Put a sleight counter on this Aura and choose a color. X is the
//	 number of sleight counters on this Aura."
//
// X is defined by the text (CR 107.3c): it is the number of sleight
// counters on the Aura as the ability is activated, so the cost is {1}
// per counter and nothing asks for an X (Skeleton Scavengers' component,
// effects.PayOnePerCounterOnThis; #5458, S82). Each new colour replaces
// the stored one, so the prevention always reads the last chosen colour
// (Prismatic Ward's prevention).
//
// No simplification.
func init() {
	const name = "Chromatic Armor"
	effects.Register(effects.Spec{
		OracleID:     "65b3a40e-1d2b-4b24-996f-c935414ded7d",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForProtection, name),
		Replacements: []game.ReplacementEffect{
			effects.OldB031SelfEntersWithCounters(chromaticArmorSleight, 1),
			effects.PreventDamageToAttachedFromChosenColorB829(name + " — prevent all damage that would be dealt to enchanted creature by sources of the last chosen color"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}: Put a sleight counter on this Aura and choose a color. X is the number of sleight counters on this Aura.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.PayOnePerCounterOnThis(chromaticArmorSleight),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				if err := (effects.AddCounter{Target: item.SourceCardID, Kind: chromaticArmorSleight, N: 1}).Apply(ctx); err != nil {
					return err
				}
				// "and choose a color": the new colour replaces the stored
				// one, so it is the last chosen.
				return effects.ChooseColorAsEnters(game.ColorForProtection, name)(&game.Card{InstanceID: item.SourceCardID, Controller: item.Controller}, ctx)
			},
		}},
	})
}
