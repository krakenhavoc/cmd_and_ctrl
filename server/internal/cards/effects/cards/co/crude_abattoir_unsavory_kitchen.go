package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crude Abattoir // Unsavory Kitchen — Enchantment — Room {R} // {2}{R}
// (Alchemy: Duskmourn, S82 GAP7 f120, #6479):
//
//	Crude Abattoir: "When you unlock this door, this Room deals 2 damage to
//	 target creature."
//	Unsavory Kitchen: "Whenever a source you control deals noncombat damage to
//	 a creature, choose a creature card in your hand. It perpetually gets
//	 +2/+0 and gains haste."
//
// The lifecycle of a Room is the engine's (CR 709.5). The kitchen triggers once
// per damage event, for a source you control (a permanent or the spell still on
// the stack) and a creature (any player's); the pick is a choice made as the
// trigger resolves and stays hidden, and the change is the card's own (S7-04
// plus a perpetual haste).
//
// No simplification.
var unsavoryKitchenPick = effects.Gap7ChooseInHand("choose-cards/gap7-f120-unsavory-kitchen-pump",
	"Unsavory Kitchen — choose a creature card in your hand; it perpetually gets +2/+0 and gains haste",
	func(c game.Card) bool { return c.IsCreature() },
	func(g *game.Game, id uuid.UUID) error {
		if err := g.PerpetuallyModifyForEffect(id, "Unsavory Kitchen", game.ModifyPTMod(2, 0)); err != nil {
			return err
		}
		return g.GainKeywordPerpetuallyForEffect(id, "haste")
	})

func init() {
	effects.Register(effects.Room(effects.RoomSpec{
		OracleID:     "52963d93-a90c-41a6-984d-fbc49ebfb20a",
		Name:         "Crude Abattoir // Unsavory Kitchen",
		Completeness: effects.CompletenessFull,
		Left: effects.Door{Triggered: []game.TriggeredAbility{effects.TriggerWithPurpose(effects.Targeting(
			effects.WhenYouUnlockThisDoor(game.DoorLeft, "Crude Abattoir — this Room deals 2 damage to target creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 2}.Apply(ctx)
					}
					return nil
				}),
			effects.TargetCreature("target creature"),
		), effects.ForTargets(effects.DamageToTarget(0, 2)))}},
		Right: effects.Door{Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Combat || ev.Amount <= 0 {
					return false
				}
				target, ok := g.LookupCardForEffect(ev.Target)
				if !ok || !target.IsCreature() {
					return false
				}
				controller, ok := effects.B34DamageSourceController(ev, g)
				return ok && controller == source.Controller
			}, "Unsavory Kitchen — choose a creature card in your hand; it perpetually gets +2/+0 and gains haste", unsavoryKitchenPick),
		}},
	}))
}
