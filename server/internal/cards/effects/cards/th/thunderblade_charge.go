package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thunderblade Charge — Sorcery {1}{R}{R} (Future Sight, #5594):
//
//	"Thunderblade Charge deals 3 damage to any target.
//	 Whenever one or more creatures you control deal combat damage to a player,
//	 if this card is in your graveyard, you may pay {2}{R}{R}{R}. If you do, you
//	 may cast it without paying its mana cost."
//
// The spell is a plain 3 damage. The second ability is a graveyard trigger
// (CR 113.6) that fires once per damaged player in a combat damage step
// (Pyrewild Shaman's shape, CR 603.2c). Its intervening "if" (CR 603.4) is
// checked as it resolves and again after the payment: the card must still be
// that same card in the graveyard (CR 400.7). Paying {2}{R}{R}{R} offers the
// free cast during the resolution (CR 608.2g, Cmdr2S42FreeGraveyardCast): a
// {0}, flash-timed, cast-only permission over this card; declined, it stays
// in the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4f31434-b7c4-489b-9385-70ee0cc3125e",
		Name:         "Thunderblade Charge",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 3)),
		OnResolve:    effects.DamageToFirstTargetStep(3),
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(nil,
				"Thunderblade Charge — you may pay {2}{R}{R}{R}; if you do, you may cast it without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					if !thunderbladeChargeInGraveyard(g, item) {
						return nil
					}
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{2}{R}{R}{R}",
						Question: "Thunderblade Charge — pay {2}{R}{R}{R} to cast it from your graveyard without paying its mana cost?",
						Then:     thunderbladeChargePaid,
					}.Apply(effects.NewContext(g, item))
				})),
		},
	})
}

// thunderbladeChargeInGraveyard is the intervening "if this card is in your
// graveyard" (CR 603.4): the card is in a graveyard and is not a new object
// since the trigger was put on the stack.
func thunderbladeChargeInGraveyard(g *game.Game, item *game.StackItem) bool {
	z := g.FindCardZoneForEffect(item.SourceCardID)
	return z != nil && z.Kind == game.ZoneGraveyard && !effects.SourceIsNewObject(g, item)
}

// thunderbladeChargePaid is the paid half, keyed: the free cast of this card.
var thunderbladeChargePaid = effects.PayUnlessBranches("pay-unless/thunderblade-charge-cast",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		if !thunderbladeChargeInGraveyard(ctx.Game, ctx.Item) {
			return nil
		}
		effects.Cmdr2S42FreeGraveyardCast(ctx, "Thunderblade Charge", effects.AnySpell, false, []uuid.UUID{ctx.Source()})
		return nil
	}, nil)
