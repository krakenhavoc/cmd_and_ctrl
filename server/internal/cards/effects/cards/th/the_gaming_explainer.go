package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Gaming Explainer — Legendary Planeswalker — Explainer {3}{U}{R},
// loyalty 5 (Unknown Event playtest):
//
//	"+1: Draw a card. Add two mana of any one color. Spend this mana only
//	 to cast spells or activate abilities that have reminder text. (This is
//	 reminder text.)
//	 −3: For each player, return up to one target nonland permanent that
//	 player controls without reminder text to its owners hand.
//	 −7: Exile the top seven cards of your library. Cast any number of
//	 spells from among them with reminder text without paying their mana
//	 costs.
//	 The Gaming Explainer can be your commander."
//
// The +1's mana carries game.ManaRestrictReminderText (S82 seam S11-08):
// it pays for a spell whose card has reminder text
// (Card.PrintedHasReminderText) or an activated ability whose own printed
// line does (game.AbilityRowHasReminderText). The −3 is one "up to one"
// clause per seat counted from you (Unexplained Absence's), each limited to
// nonland permanents without reminder text; the picks still legal return
// together. The −7 is Kylox's exile-and-cast-any-number offer narrowed to
// cards with reminder text (PermissionFilter.ReminderTextOnly). "Can be your
// commander" is deck construction, read from the oracle text.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f541febe-c0bb-4e52-ae6b-b5d436bada1f",
		Name:            "The Gaming Explainer",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 5,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Draw a card. Add two mana of any one color. Spend this mana only to cast spells or activate abilities that have reminder text.",
				Purpose: game.Purpose{Draws: 1},
				Cost:    effects.LoyaltyCost(1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
						return err
					}
					return effects.AddMana{
						Produced:     effects.OneColorOfAmount(2),
						Restrictions: []string{game.ManaRestrictReminderText},
					}.Apply(ctx)
				},
			},
			{
				Label:   "−3: For each player, return up to one target nonland permanent that player controls without reminder text to its owner's hand.",
				Cost:    effects.LoyaltyCost(-3),
				Targets: effects.GamingExplainerSeatClauses(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							ids = append(ids, t.ID)
						}
					}
					if len(ids) > 0 {
						g.BounceCardsToHandForEffect(ids)
					}
					return nil
				},
			},
			{
				Label: "−7: Exile the top seven cards of your library. Cast any number of spells from among them with reminder text without paying their mana costs.",
				Cost:  effects.LoyaltyCost(-7),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.ExileTopAnyNumberFreeCast(effects.NewContext(g, item), 7, game.PermissionFilter{ReminderTextOnly: true})
				},
			},
		},
	})
}
