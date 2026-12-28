package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stalking Leonin — Creature — Cat Archer {2}{W}, 3/3 (Murders at Karlov
// Manor Commander):
//
//	"When this creature enters, secretly choose an opponent.
//	 Reveal the player you chose: Exile target creature that's attacking
//	 you if it's controlled by the chosen player. Activate only once."
//
// The choice is stored on the permanent, visible to nobody until the
// reveal (the same secret choice A Killer Among Us uses). Revealing is the
// cost, so the ability can be activated only by the player who chose, and
// only while a choice exists. The target is any creature attacking you
// (CR 506.3: not one attacking your planeswalker); on resolution it is
// exiled only if the chosen player controls it. "Activate only once"
// spends the ability even when the target was not the chosen player's.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6ec98a34-5c04-423c-98e5-8cf3047135c1",
		Name:         "Stalking Leonin",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Stalking Leonin — secretly choose an opponent", func(g *game.Game, item *game.StackItem) error {
				g.QueueSecretPlayerChoiceForEffect(item.Controller, item.SourceCardID,
					"Stalking Leonin — secretly choose an opponent (only you see the answer until you reveal it)",
					effects.NewContext(g, item).Opponents(), game.ControlForDefense)
				return nil
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:     "Reveal the player you chose: Exile target creature that's attacking you if it's controlled by the chosen player. Activate only once.",
			Purpose:   game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
			Cost:      effects.RevealSecretChoice(),
			Condition: effects.YouSecretlyChoseForThis,
			OnlyOnce:  true,
			Targets:   effects.TargetCreature("target creature that's attacking you", effects.AttackingYou()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ts := ctx.LegalTargets()
				chosen := effects.TheRevealedPlayer(ctx)
				if len(ts) == 0 || chosen == uuid.Nil {
					return nil
				}
				c, ok := g.LookupCardForEffect(ts[0].ID)
				if !ok || c.Controller != chosen {
					return nil
				}
				return effects.ExileTarget{Target: ts[0].ID}.Apply(ctx)
			},
		}},
	})
}
