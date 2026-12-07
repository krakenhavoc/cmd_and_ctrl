package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Forgeborn Phoenix — Artifact Creature — Equipment Phoenix {1}{R}{R}, 2/2
// (Alchemy: Kamigawa, S82 GAP8 g008, #6479):
//
//	"Flying
//	 Equipped creature has flying.
//	 Whenever Forgeborn Phoenix or equipped creature dies, it perpetually
//	 gains 'Whenever an equipped creature you control deals combat damage to a
//	 player or planeswalker, return this card from your graveyard to
//	 battlefield tapped.'
//	 Reconfigure {R}"
//
// The gained trigger is a graveyard bundle this card registers (ADR 0093),
// granted perpetually (S7-04) to the card that died as it lies in the
// graveyard (a token that died gets nothing, CR 111.7): it watches from the
// graveyard alone (S8-02). "You" is the card's owner.
//
// No simplification.
func init() {
	const key = "forgeborn-phoenix/return-from-graveyard"
	effects.Register(effects.Spec{
		OracleID:        "79b3bf2d-4608-43cb-8954-3620f3058dc4",
		Name:            "Forgeborn Phoenix",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static:          []game.StaticAbility{effects.GrantToAttached("flying")},
		Activated:       effects.Reconfigure("{R}"),
		Grants: []effects.AbilityGrant{{
			Key:  key,
			Zone: game.ZoneGraveyard,
			Triggered: []game.TriggeredAbility{
				effects.InGraveyard(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
						return false
					}
					src, ok := g.LookupCardForEffect(ev.Source)
					if !ok || src.Controller != source.Controller || !effects.IsEquippedCreature(g, src) {
						return false
					}
					if g.PlayerByIDForEffect(ev.Target) != nil {
						return true
					}
					c, ok := g.LookupCardForEffect(ev.Target)
					return ok && c.IsPlaneswalker()
				}, "Forgeborn Phoenix's gift — return this card from your graveyard to the battlefield tapped",
					effects.Gap8ReturnThisFromGraveyardTapped)),
			},
			Text: "Whenever an equipped creature you control deals combat damage to a player or planeswalker, return this card from your graveyard to battlefield tapped.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
				return effects.ThisDied(ev, source, c, g) || effects.EquippedCreatureDied(ev, source)
			}, "Forgeborn Phoenix — it perpetually gains a return-from-the-graveyard trigger",
				func(g *game.Game, item *game.StackItem) error {
					id := item.Trigger.Event.CardID
					if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
						return nil
					}
					return effects.PerpetuallyModifyCard(effects.NewContext(g, item), id, game.GrantAbilitiesMod(key))
				}),
		},
	})
}
