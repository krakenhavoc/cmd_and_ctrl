package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bow to My Command — Ongoing Scheme (Archenemy: Nicol Bolas, S8-31,
// #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 As you set this scheme in motion, choose an opponent.
//	 Creatures the chosen player controls can't attack you or planeswalkers
//	 you control.
//	 At the beginning of your opponents' end step, they may tap any number
//	 of untapped creatures they control with total power 8 or greater. If
//	 they do, abandon this scheme."
//
// The opponent is chosen as the scheme turns face up (Spec.
// SetInMotionChoosesOpponent: no trigger, nothing can respond) and stored
// on the scheme. The static writes "can't attack you or planeswalkers you
// control" onto each creature the chosen player controls (a battle is
// neither, so it stays open). At the beginning of each opponent's end
// step that opponent picks any number of their untapped creatures; a
// non-empty pick must have total power 8 or greater (read as the pick is
// made), the creatures are tapped, and the scheme is abandoned (CR
// 701.33). Picking none declines.
//
// No simplification.
func init() {
	const name = "Bow to My Command"
	effects.Register(effects.Spec{
		OracleID:                   "9a7dd3fd-3b60-43f5-8526-769af407cd3e",
		Name:                       name,
		Completeness:               effects.CompletenessFull,
		SetInMotionChoosesOpponent: true,
		Static: []game.StaticAbility{{
			Label: "Creatures the chosen player controls can't attack you or planeswalkers you control.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source != nil && source.ChosenPlayer != uuid.Nil && target.IsCreature() && target.Controller == source.ChosenPlayer
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				if source == nil {
					return
				}
				c.AttackTargetRestrictions = append(c.AttackTargetRestrictions, game.AttackTargetRestriction{
					Source:     source.InstanceID,
					SourceName: source.Name,
					NotPlayer:  source.Controller,
				})
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, effects.ByAnOpponent,
				name+" — that opponent may tap untapped creatures with total power 8 or greater; if they do, abandon this scheme",
				bowToMyCommandEndStep),
		},
	})
}

// bowToMyCommandEndStep offers the end step's player (an opponent of the
// archenemy) the pick.
func bowToMyCommandEndStep(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	who := item.Trigger.Event.Actor
	return effects.ChoosePermanents{
		Player:   who,
		Of:       []uuid.UUID{who},
		Question: "Bow to My Command — you may tap any number of untapped creatures you control with total power 8 or greater; if you do, the scheme is abandoned (choose none to decline)",
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			out := effects.PermanentsControlledByMatching(g, of, effects.And(effects.Creature(), effects.Untapped()))
			if len(out) == 0 {
				return nil, 0, 0
			}
			return out, 0, len(out)
		},
		Keyed: bowToMyCommandTapped,
	}.Apply(effects.NewContext(g, item))
}

// bowToMyCommandTapped taps the creatures and abandons the scheme. An
// on-disk key.
var bowToMyCommandTapped = effects.RegisterPermanentsPick("prompt-run/bow-to-my-command-tap", effects.PermanentsDef{
	Validate: func(picked []game.Card) bool {
		if len(picked) == 0 {
			return true
		}
		total := 0
		for _, c := range picked {
			total += c.CurrentPower()
		}
		return total >= 8
	},
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		ids := picked.Cards()
		if len(ids) == 0 {
			return nil
		}
		if err := effects.TapEach(ctx, ids); err != nil {
			return err
		}
		effects.AbandonThisScheme(ctx.Game, ctx.Item)
		return nil
	},
})
