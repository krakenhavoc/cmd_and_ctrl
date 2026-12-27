package cardsj

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jester's Scepter — Artifact {3} (Coldsnap, S82, #5597):
//
//	"When this artifact enters, exile the top five cards of target player's
//	 library face down. You may look at those cards for as long as they
//	 remain exiled.
//	 {2}, {T}, Put a card exiled with this artifact into its owner's
//	 graveyard: Counter target spell if it has the same name as that card."
//
// The exile is game.ExileTopFaceDownLinkedSeenByForEffect: one batch, face
// down, linked to this object (CR 607.2a), and the trigger's controller (the
// "you", CR 109.5) becomes a knower of each card for as long as it stays in
// exile (CR 406.3). The look does not follow the Scepter if another player
// gains control of it. The cost is the processing component read against the
// cards exiled with this object (ProcessCardExiledWithThis); a payer who may
// look at a face-down card picks that card, and the card really moved is
// recorded on PaidCost.Processed, which the counter reads as "that card".
// The same-name test is made as the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "396b943c-b45d-4e5b-a9c1-f70bc603ee9f",
		Name:         "Jester's Scepter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Jester's Scepter — exile the top five cards of target player's library face down",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok || t.Kind != game.TargetPlayer {
						return nil
					}
					source, _ := g.SourceObjectForEffect(item)
					return g.ExileTopFaceDownLinkedSeenByForEffect(source, t.ID, ctx.Controller(), 5)
				}),
				effects.TargetPlayer("target player")),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Put a card exiled with this artifact into its owner's graveyard: Counter target spell if it has the same name as that card.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.ProcessCardExiledWithThis("a card exiled with this artifact", nil)),
			Targets: effects.TargetSpell("target spell"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if len(item.Paid.Processed) == 0 {
					return nil
				}
				that, ok := g.LookupCardForEffect(item.Paid.Processed[0])
				if !ok || that.Name == "" {
					return nil
				}
				ctx := effects.NewContext(g, item)
				targets := ctx.LegalTargets()
				if len(targets) == 0 {
					return nil
				}
				spell, ok := g.LookupCardForEffect(targets[0].ID)
				if !ok || !strings.EqualFold(spell.Effective().Name, that.Name) {
					return nil
				}
				return effects.CounterTarget{StackID: targets[0].ID}.Apply(ctx)
			},
		}},
	})
}
