package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Faces of the Past — Enchantment {2}{U} (Scourge, S82 older-set gap d028,
// #5608):
//
//	"Whenever a creature dies, tap all untapped creatures that share a creature
//	 type with it or untap all tapped creatures that share a creature type with
//	 it."
//
// One trigger for each creature that dies. As it resolves its controller chooses
// which half to do (a yes/no with the two halves as the answers); the creatures
// are those on the battlefield as it resolves that share a creature type with the
// one that died, read as it last existed (CR 603.10a). A changeling shares a type
// with every creature that has a type (CR 702.73a).
//
// No simplification.
func init() {
	const label = "Faces of the Past — tap all untapped, or untap all tapped, creatures that share a creature type with it"
	effects.Register(effects.Spec{
		OracleID:     "c8cd2b52-6d32-413f-9b26-2f9d436dbeae",
		Name:         "Faces of the Past",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.DiedCreature(ev, g)
				return ok
			}, label, func(g *game.Game, item *game.StackItem) error {
				return effects.MayChoice{
					Question: "Faces of the Past — tap the untapped creatures that share a type with it (yes) or untap the tapped ones (no)?",
					YesLabel: "Tap all untapped creatures that share a type",
					NoLabel:  "Untap all tapped creatures that share a type",
					Then:     facesOfThePastAnswer,
				}.Apply(effects.NewContext(g, item))
			})),
		},
	})
}

// facesOfThePastAnswer does the chosen half. An on-disk key: never renamed,
// never reused.
var facesOfThePastAnswer = effects.MayYesNo("confirm/faces-of-the-past-tap-or-untap",
	func(ctx *effects.Context, _ game.ConfirmAnswer) error { return facesOfThePastDo(ctx, true) },
	func(ctx *effects.Context, _ game.ConfirmAnswer) error { return facesOfThePastDo(ctx, false) })

func facesOfThePastDo(ctx *effects.Context, tap bool) error {
	ev := ctx.Trigger().Event
	var ids []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if !c.IsCreature() || c.Tapped == tap || !effects.OldD028SharesTypeWithTheDead(ev, &c) {
			continue
		}
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		var err error
		if tap {
			err = effects.TapTarget{Target: id}.Apply(ctx.AsGroupMember())
		} else {
			err = ctx.Game.UntapTargetForEffect(id)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
