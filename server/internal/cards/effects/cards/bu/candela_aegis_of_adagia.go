package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Candela, Aegis of Adagia — Legendary Artifact — Spacecraft {W}, 3/3 at 8+
// (Alchemy: Edge of Eternities, S82 GAP7 f123, #6479):
//
//	"Flash
//	 When Candela enters, return up to one target creature you control to its
//	 owner's hand. It perpetually gets +1/+1.
//	 Station (Tap another creature you control: Put charge counters equal to
//	 its power on this Spacecraft. Station only as a sorcery.)
//	 8+ | Flying
//	 Whenever Candela deals combat damage to a player, you may put a creature
//	 card with mana value 3 or less from your hand onto the battlefield."
//
// The enter trigger bounces the chosen creature and, if it reached the hand,
// gives its card the perpetual +1/+1 (S7-04). At eight charge counters Candela
// is a 3/3 artifact creature with flying (SpacecraftAt, ThresholdKeywords) and
// its combat damage trigger works (gated on the same threshold).
//
// No simplification.
func init() {
	grow := game.RegisterTail("candela/bounced-grows", func(g *game.Game, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := g.PerpetuallyModifyForEffect(id, "Candela, Aegis of Adagia", game.ModifyPTMod(1, 1)); err != nil {
				return err
			}
		}
		return nil
	})
	enter := effects.Targeting(effects.WhenThisEnters("Candela, Aegis of Adagia — return up to one target creature you control to its owner's hand; it perpetually gets +1/+1",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				return effects.BounceToHand{Target: t.ID, ThenTail: game.KeyedTail{Ref: grow, Player: item.Controller, Source: ctx.Source()}}.Apply(ctx)
			}
			return nil
		}), effects.TargetCreature("up to one target creature you control", effects.YouControl()).WithCount(0, 1))
	hit := effects.WheneverThisDealsCombatDamageToAPlayer("Candela, Aegis of Adagia — you may put a creature card with mana value 3 or less from your hand onto the battlefield",
		effects.Do(effects.PutFromHandOntoBattlefield{
			Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.IsCreature() && c.ManaValue() <= 3 },
			Optional: true,
			Label:    "Candela, Aegis of Adagia — you may put a creature card with mana value 3 or less from your hand onto the battlefield",
		}))
	hit.ActiveWhen = effects.AtChargeCounters(8)
	effects.Register(effects.Spec{
		OracleID:        "2db9e07f-d149-447a-b855-ef471274b326",
		Name:            "Candela, Aegis of Adagia",
		Purpose:         game.Purpose{Answers: game.AnswerSurvive | game.AnswerPump | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Activated:       []effects.ActivatedAbility{effects.Station()},
		Static:          append(effects.SpacecraftAt(8, 3, 3), effects.ThresholdKeywords(8, "flying")),
		Triggered:       []game.TriggeredAbility{enter, hit},
	})
}
