package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Ice Dancer — Legendary Creature — Human Athlete {R}{W}{U}, 2/2
// (Unknown Event, S82 gap7 batch f074, #6479):
//
//	"{2}, {Q}: The Ice Dancer gains flying until end of turn. ({Q} is the
//	 untap symbol.)
//	 Whenever The Ice Dancer deals combat damage to a player, create a Gold
//	 token. Then you draw X cards and gain X life, where X is the number of
//	 artifact tokens you control. The Ice Dancer deals X damage to each
//	 opponent."
//
// {Q} is Silkbind Faerie's untap cost: it needs the creature tapped. X is
// counted after the Gold token exists, as the trigger resolves, so the new
// token counts; the three results use that one X. The damage is dealt by The
// Ice Dancer (as it last existed if it has left, CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f713356f-2b5e-47e7-8488-a79cd7c9e505",
		Name:         "The Ice Dancer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {Q}: The Ice Dancer gains flying until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &game.Pump{Keywords: []string{"flying"}}},
			Cost:    effects.OldB531UntapCost("{2}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) {
					return nil
				}
				return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"flying"}, Label: "The Ice Dancer — flying"}.Apply(effects.NewContext(g, item))
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("The Ice Dancer — create a Gold token, then draw X cards, gain X life and deal X damage to each opponent",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.CreateToken{Template: effects.GoldToken(), N: 1}).Apply(ctx); err != nil {
						return err
					}
					x := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsToken() && c.HasCardType("artifact") {
							x++
						}
					}
					if x <= 0 {
						return nil
					}
					if err := (effects.DrawCards{N: x}).Apply(ctx); err != nil {
						return err
					}
					if err := (effects.GainLife{Player: item.Controller, Amount: x}).Apply(ctx); err != nil {
						return err
					}
					return effects.DamageEachOpponent{N: x}.Apply(ctx)
				}),
		},
	})
}
