package cardsth

import (
	"errors"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// That's No Moonmist — {1}{G} Instant (Unknown Event, S82 gap7 f071, #6479):
//
//	"Transform all artifacts and Phyrexian creatures on their front face.
//	 Prevent all combat damage that would be dealt this turn by creatures
//	 other than Phyrexians. (Only double-faced cards and tokens can be
//	 transformed.)"
//
// Moonmist's shape: the set to transform is read once, before any of it
// turns (CR 608.2h), and only permanents that are double-faced and showing
// their front face are in it; the shield exempts Phyrexians the way
// Moonmist's exempts Werewolves and Wolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "27acda46-4d6b-4072-9d52-380308e517f9",
		Name:         "That's No Moonmist",
		Purpose:      game.Purpose{Answers: game.AnswerPrevent, PreventsOnlyCombatDamage: true},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			phyrexian := ctx.TextSubtype("Phyrexian")
			var ids []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if len(c.Faces) < 2 || c.ActiveFace != 0 {
					continue
				}
				if c.IsArtifact() || (c.IsCreature() && c.HasSubtype(phyrexian)) {
					ids = append(ids, c.InstanceID)
				}
			}
			for _, id := range ids {
				if err := ctx.Game.TransformPermanentForEffect(id); err != nil && !errors.Is(err, game.ErrCardNotFound) {
					return err
				}
			}
			return effects.CombatShieldAgainstCreatures(effects.ExceptSubtypes("Phyrexian")).Apply(ctx)
		},
	})
}
