package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Putrefying Rotboar — Creature — Elemental Boar {2}{B}{B}, 4/5 (Alchemy:
// Bloomburrow, S82 GAP8 g006, #6479):
//
//	"Lifelink
//	 Whenever a Boar you control attacks, each nonland card in defending
//	 player's hand perpetually gains 'When you cast this spell, you lose 1
//	 life.'"
//
// The gained trigger is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04) and harvested from the stack when the card is cast
// (game.perpetualFromStackTriggersOf); "you" is its caster. The defending
// player is the player the Boar attacked, or the controller of the
// planeswalker or battle it attacked; the hand is read as the trigger
// resolves.
//
// No simplification.
func init() {
	const key = "putrefying-rotboar/cast-lose-life"
	effects.Register(effects.Spec{
		OracleID:        "055e3ea0-266b-4ec6-b8fa-70a96d5e8581",
		Name:            "Putrefying Rotboar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Grants:          []effects.AbilityGrant{effects.Gap8CastLoseLifeGrant(key, 1)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if !effects.AttackDeclaredByYou(ev, source.Controller) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.HasSubtype(source.TextSubtype("Boar"))
			}, "Putrefying Rotboar — each nonland card in defending player's hand perpetually gains \"When you cast this spell, you lose 1 life.\"",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					defender := effects.DefendingPlayerOfAttack(g, item.Trigger.Event)
					return effects.Gap8EachCardInHand(ctx, defender, effects.Gap8NonlandCard, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
