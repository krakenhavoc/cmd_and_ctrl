package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flametongue Kavu Avatar — Vanguard (MTGO Vanguard, hand +0, life -6):
//
//	"Whenever a nontoken creature you control enters, that creature deals
//	 X damage to target creature, where X is a number chosen at random
//	 from 0 to 4."
//
// A triggered ability of a vanguard (CR 902.7, ADR 0232). The target is
// any creature (the entering one too). X is chosen as the ability
// resolves, on the keyed random stream; the damage's source is the
// creature that entered, by last-known information if it has left (CR
// 608.2h). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c69c410e-dabc-422c-9b3e-8efeec6daa7a",
		Name:         "Flametongue Kavu Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.On(game.EventETB, effects.ANontokenCreatureEnteredUnderYourControl,
				"Flametongue Kavu Avatar — that creature deals 0 to 4 damage, at random, to target creature",
				flametongueAvatarDamage), effects.TargetCreature("target creature")),
		},
	})
}

// flametongueAvatarDamage is "that creature deals X damage to target
// creature, where X is a number chosen at random from 0 to 4".
func flametongueAvatarDamage(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	target := effects.FirstLegalBattlefieldTarget(ctx)
	obj := ctx.Trigger().Object
	if target == uuid.Nil || obj == nil {
		return nil
	}
	x := g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), 5)
	ref := obj.Ref()
	return effects.DealDamage{SourceObject: &ref, Target: target, Amount: x}.Apply(ctx)
}
