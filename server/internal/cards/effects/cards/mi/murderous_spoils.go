package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Murderous Spoils — Instant {5}{B} (Darksteel, S82 OLD gap batch d065, #5605):
//
//	"Destroy target nonblack creature. It can't be regenerated. You gain
//	 control of all Equipment that were attached to it. (This effect lasts
//	 indefinitely.)"
//
// Befoul's destruction with no regeneration. The Equipment is read first, as
// the spell resolves and before the creature is destroyed (a destroyed
// creature's Equipment is unattached by a state-based action, so reading it
// afterwards finds none), and each one is taken with no end (CR 611.2a), as a
// group member so a pinned object that has since left is skipped. A creature
// that is not destroyed (an indestructible one) still gives up its Equipment,
// as the spell's second sentence does not depend on the first.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e911f9d9-da04-4997-a8d7-449b566cd1ce",
		Name:         "Murderous Spoils",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target nonblack creature", effects.NonBlack()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			host := item.Targets[0].ID
			var gear []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.AttachedTo.ID == host && c.AttachedTo.Kind == game.TargetCard && c.HasSubtype("Equipment") {
					gear = append(gear, c.InstanceID)
				}
			}
			if err := (effects.DestroyTarget{Target: host, CantBeRegenerated: true}).Apply(ctx); err != nil {
				return err
			}
			for _, id := range gear {
				if err := (effects.GainControl{Target: id, Duration: game.IndefiniteDuration(), Label: "Murderous Spoils — gain control"}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
