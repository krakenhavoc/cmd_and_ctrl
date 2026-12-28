package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nature Shields Its Own — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f220, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Whenever a creature attacks and isn't blocked, if you're the defending
//	 player, create a 0/1 green Plant creature token that's blocking that
//	 creature.
//	 When four or more creatures attack you, abandon this scheme at end of
//	 combat."
//
// The first ability is one trigger for each attacker a completed block
// declaration left unblocked (CR 509.3g, EventAttacksUnblocked) that is
// attacking the archenemy; the Plant is created blocking that attacker (CR
// 506.3c, 509.1g: it was never declared as a blocker). The second is a trigger
// on an attack declaration at the archenemy with four or more creatures
// attacking them (counted as the batch is declared, CR 508.1), which sets up a
// delayed ability that abandons the scheme (CR 701.33) as combat ends; the
// scheme, face down by then or not, is abandoned only if it is still this
// face-up scheme.
//
// No simplification.
func init() {
	const name = "Nature Shields Its Own"
	effects.Register(effects.Spec{
		OracleID:     "42154243-377f-4453-9d24-3c7f0e7ec550",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttacksUnblocked, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return source != nil && ev.Actor == source.Controller
			}, name+" — create a 0/1 green Plant creature token that's blocking that creature",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					attacker := item.Trigger.Event.CardID
					if !ctx.TriggerSubjectHere(attacker) {
						// The token enters blocking nothing (CR 506.3e).
						attacker = uuid.Nil
					}
					return g.CreateTokensBlockingForEffect(item.Controller, ctx.TextToken(effects.TokenCard("0/1 green Plant")), 1, attacker)
				}),
			effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return source != nil && ev.Target == source.Controller && effects.CreaturesAttackingPlayer(g, source.Controller) >= 4
			}, name+" — abandon this scheme at end of combat",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ScheduleDelayedTrigger{
						At:    game.StepEndCombat,
						Label: name + " — abandon this scheme",
						Body:  natureShieldsAbandon,
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// natureShieldsAbandon is the delayed half: abandon the scheme. An on-disk key.
var natureShieldsAbandon = game.SimpleDelayedBody("nature-shields-its-own/abandon", func(g *game.Game, item *game.StackItem) error {
	g.AbandonSchemeForEffect(item.SourceCardID)
	return nil
})
