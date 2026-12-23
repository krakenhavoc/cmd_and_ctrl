package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lyzolda, the Blood Witch Avatar — Vanguard (MTGO Vanguard, hand -1, life -1):
//
//	"Hellbent — As long as you have no cards in hand, if a source you
//	 control would deal damage to a permanent or player, it deals double
//	 that damage to that permanent or player instead.
//	 Hellbent — At the beginning of your end step, if you have no cards in
//	 hand, each of your opponents discards a card."
//
// A replacement effect and a triggered ability of a vanguard, working from
// the command zone (CR 902.7, ADR 0232). The doubling is a CR 614.1
// replacement that applies while its owner's hand is empty, to damage from
// any source they control (a permanent or a spell); the trigger has an
// intervening "if" (CR 603.4), checked as the end step begins and as it
// resolves. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c5f82905-ffdf-4eb3-85b4-e54789364dd7",
		Name:         "Lyzolda, the Blood Witch Avatar",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageSource == uuid.Nil {
					return false
				}
				p := g.PlayerByIDForEffect(src.Controller)
				if p == nil || (p.Hand != nil && p.Hand.Size() > 0) {
					return false
				}
				ch, ok := effects.DamageSourceCharacteristics(ev, g)
				return ok && ch.Controller == src.Controller
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount *= 2
				return nil
			},
			Modification: game.ModifyMultiply(2),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Lyzolda, the Blood Witch Avatar: hellbent — a source you control deals double damage",
		}},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondGapB09YouHaveNoCardsInHand{},
				effects.AtYourEndStep("Lyzolda, the Blood Witch Avatar — hellbent: each of your opponents discards a card", effects.EachOpponentDiscardsOne)),
		},
	})
}
