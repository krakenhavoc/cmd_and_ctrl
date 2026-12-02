package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pulse of the Forge — Instant {1}{R}{R} (Darksteel, S82 OLD gap batch d066,
// #5605):
//
//	"Pulse of the Forge deals 4 damage to target player or planeswalker. Then
//	 if that player or that planeswalker's controller has more life than you,
//	 return Pulse of the Forge to its owner's hand."
//
// Boros Charm's player-or-planeswalker clause. The damage is dealt, then the
// life total of the player (or of the planeswalker's controller, read as it
// last was if it died) is compared with the caster's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1c05ba3-7225-4d29-96aa-9d9c0b54de53",
		Name:         "Pulse of the Forge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 4)), Answers: game.AnswerRemove},
		Targets:      effects.TargetPlayerOrPlaneswalker(),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			t := item.Targets[0]
			who := t.ID
			if t.Kind == game.TargetCard {
				if c, ok := ctx.Game.LookupCardForEffect(t.ID); ok {
					who = c.Controller
				} else {
					who = uuid.Nil
				}
			}
			// The comparison is the damage's continuation: it reads the life
			// total the damage left, even when it paused on a CR 616 prompt.
			tail := ctx.ItemTail(pulseOfTheForgeCompare)
			tail.Carry = []uuid.UUID{who}
			if t.Kind == game.TargetPlayer {
				return ctx.Game.DealDamageToPlayerKeyedForEffect(ctx.Source(), t.ID, 4, tail)
			}
			return ctx.Game.DealDamageToCreatureKeyedForEffect(ctx.Source(), t.ID, 4, tail)
		},
	})
}

// pulseOfTheForgeCompare is "Then if that player or that planeswalker's controller
// has more life than you, return this to its owner's hand", once the damage has
// been dealt. The carried id is the player (the planeswalker's controller, read
// before the damage). An on-disk key: never renamed, never reused.
var pulseOfTheForgeCompare = effects.CardTail("tail/old-d066-pulse-of-the-forge-compare", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	foe, me := ctx.Game.PlayerByIDForEffect(o.Tail.Carry[0]), ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if foe != nil && me != nil && foe.Life > me.Life {
		effects.OldD066ReturnSpellToHand(ctx.Game, ctx.Source())
	}
	return nil
})
