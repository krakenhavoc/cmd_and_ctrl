package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dialogue Tree — Sorcery {U} (Unknown Event, S82 gap7 f055, #6479):
//
//	"Scry 1. When you do, choose one —
//	 • Yes, I understand my mission. — Draw a card.
//	 • Could you repeat that again? — Exile Dialogue Tree. Return it to its
//	   owner's hand at the beginning of the next end step."
//
// "When you do" is a modal reflexive trigger (CR 603.12, Voltstorm Angel's
// shape) raised once the scry is done: the mode is chosen as it goes on the
// stack. By then the spell has left the stack, so the second bullet exiles
// the card from the graveyard it went to, if it is still the card that
// resolved, and only a card that really reached exile is returned; the return
// is a delayed trigger for the next end step, and does nothing to a card that
// has left exile since (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "12739cc0-4286-42ff-8015-658362c2da99",
		Name:         "Dialogue Tree",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 1, Draws: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Scry{N: 1, ThenTail: ctx.ItemTail(dialogueTreeScried)}.Apply(ctx)
		},
	})
}

// dialogueTreeScried is "when you do" once the scry is over: it raises the
// modal reflexive trigger. An on-disk key.
var dialogueTreeScried = effects.CardTail("dialogue-tree/scried", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.ReflexiveTrigger{Label: "Dialogue Tree — choose one", Body: dialogueTreeModes}.Apply(ctx)
})

var dialogueTreeModes = game.ReflexiveModalBody("dialogue-tree/modes", func(uuid.UUID, game.EffectParams) *game.ModeSpec {
	return effects.ChooseOne(
		effects.ModeDoing("Yes, I understand my mission. — Draw a card.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.DrawCards{N: 1}.Apply(ctx)
			}),
		effects.ModeDoing("Could you repeat that again? — Exile Dialogue Tree. Return it to its owner's hand at the beginning of the next end step.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				src := ctx.Source()
				if z := ctx.Game.FindCardZoneForEffect(src); z == nil || z.Kind != game.ZoneGraveyard {
					return nil
				}
				return effects.ExileTarget{Target: src, ThenTail: ctx.ItemTail(dialogueTreeExiled)}.Apply(ctx)
			}),
	)
})

// dialogueTreeExiled schedules the return once the card has really reached
// exile. An on-disk key.
var dialogueTreeExiled = effects.CardTail("dialogue-tree/exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		Label: "Dialogue Tree — return it to its owner's hand",
		Cards: o.IDs,
		Body:  dialogueTreeReturnBody,
	}.Apply(ctx)
})

// dialogueTreeReturnBody returns the listed cards that are still in exile to
// their owners' hands.
var dialogueTreeReturnBody = game.SimpleDelayedBody("dialogue-tree/return-to-hand", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard {
			continue
		}
		if z := g.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneExile {
			continue
		}
		if err := (effects.BounceToHand{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
