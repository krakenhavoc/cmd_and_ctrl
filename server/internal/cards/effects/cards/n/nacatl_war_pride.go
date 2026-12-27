package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nacatl War-Pride — Creature — Cat Warrior, {3}{G}{G}{G}, 3/3:
//
//	"This creature must be blocked by exactly one creature if able.
//	 Whenever this creature attacks, create X tokens that are copies of
//	 it and that are tapped and attacking, where X is the number of
//	 creatures defending player controls. Exile the tokens at the
//	 beginning of the next end step."
//
// #1684: the "exactly one" requirement is #1597's exactlyOne kind, as
// a static. The attack trigger is Saheeli's token copy (TokenCopyTemplate,
// so each token carries the War-Pride's oracle ID and with it the same
// requirement) made tapped and attacking the War-Pride's own attack
// target, which is Adeline's shape: the tokens were never DECLARED as
// attackers, so they do not trigger again (CR 508.4). X is counted when
// the trigger resolves, off the defending player of that attack. The
// tokens are exiled by the shared end-step delayed trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "692fdca7-0eff-4d2d-b744-213b6f6e18fb",
		Name:         "Nacatl War-Pride",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.Labelled(effects.BlockRequirementWhere(game.BlockRequirementExactlyOne, effects.SelfOnly), "Must be blocked by exactly one creature if able.")},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, effects.ThisAttacked,
				"Nacatl War-Pride — X tapped and attacking token copies, where X is the number of creatures defending player controls",
				nacatlWarPrideCopies),
		},
	})
}

func nacatlWarPrideCopies(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	target := item.Trigger.Event.Target
	defender := g.DefendingPlayerForAttackForEffect(target)
	if defender == uuid.Nil {
		return nil
	}
	x := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsCreature() && c.Controller == defender {
			x++
		}
	}
	if x == 0 {
		return nil
	}
	tmpl, ok := effects.TokenCopyTemplate(g, item.SourceCardID)
	if !ok {
		return nil
	}
	return effects.CreateTokensAttackingYourChoice{
		Template: tmpl,
		Copy:     true,
		N:        x,
		Tapped:   true,
		Prefer:   target,
		Label:    "Nacatl War-Pride",
		Tail:     game.KeyedTail{Ref: nacatlWarPrideExile},
	}.Apply(effects.NewContext(g, item))
}

// nacatlWarPrideExile is "exile the tokens at the beginning of the next end
// step". An on-disk key: never renamed, never reused.
var nacatlWarPrideExile = effects.AttackingTokensThen("attacking-tokens/nacatl-war-pride-exile-the-tokens",
	func(ctx *effects.Context, created []uuid.UUID, _ game.KeyedTail) error {
		if len(created) == 0 {
			return nil
		}
		return effects.ScheduleDelayedTrigger{
			At:         game.StepEnd,
			Controller: ctx.Controller(),
			Label:      "Nacatl War-Pride — exile the tokens",
			Cards:      created,
			Body:       effects.ExileListedCardsBody,
		}.Apply(ctx)
	})
