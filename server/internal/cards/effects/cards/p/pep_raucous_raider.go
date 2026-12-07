package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pep, Raucous Raider — Legendary Creature — Noggle Rogue {2}{R}{G}, 3/3
// (Alchemy: Eldraine, S82 gap8 g004, #6479):
//
//	"Trample, haste
//	 Whenever a creature you control deals combat damage to a player, exile the
//	 top card of that player's library. It perpetually becomes an artifact if it's
//	 a nonland permanent card. Until end of turn, you may play the exiled card.
//	 {T}, Sacrifice an artifact: Add three mana of any one color."
//
// One trigger per damage event (each creature's damage to each player is its
// own, CR 510.2 with a separate event per recipient). "That player" is the
// damaged player. The card is exiled with a play permission for its controller
// until end of turn (impulse exile, any other player's card, mana as normal),
// and a nonland permanent card in it perpetually becomes an artifact and loses
// its other card types (CR 205.1a), as the f118 cards read it: a creature card
// played that way is an artifact spell and no creature. Lands and instants and
// sorceries are only exiled. The mana ability is Black Lotus's three mana of
// one colour with Priest of Yawgmoth's sacrifice of an artifact (it may be Pep
// itself only if Pep is an artifact: it is not).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "355ed68c-1b8f-4f30-acab-1d214ccd86d8",
		Name:            "Pep, Raucous Raider",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample", "haste"},
		ManaAbilities: []effects.ManaAbility{{
			Cost: effects.ManaAbilityCost{
				Tap:            true,
				SacrificeOther: effects.SacrificeN(1, "an artifact", effects.Artifact()).SacrificeOther,
			},
			Produced: effects.OneColorOfAmount(3),
			Label:    "{T}, Sacrifice an artifact: Add three mana of any one color",
			Answers:  game.AnswerSacOutlet,
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 || g.PlayerByIDForEffect(ev.Target) == nil {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.Source)
				return ok && c.IsCreature() && c.Controller == source.Controller
			}, "Pep, Raucous Raider — exile the top card of that player's library; it perpetually becomes an artifact if it's a nonland permanent card; until end of turn you may play it",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					e := effects.ExileTopWithPermission{From: item.Trigger.Event.Target, GrantTo: item.Controller, N: 1}
					ids, err := g.ExileTopWithPermissionForEffect(e.From, e.GrantTo, 1, e.Permission())
					if err != nil {
						return err
					}
					for _, id := range ids {
						c, ok := g.LookupCardForEffect(id)
						if !ok || c.IsLand() || !c.IsPermanent() {
							continue
						}
						if err := effects.Gap7PerpetuallyBecomesOnly(ctx, id, "Artifact"); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
