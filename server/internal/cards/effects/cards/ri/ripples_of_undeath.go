package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ripples of Undeath — Enchantment {1}{B}:
//
//	"At the beginning of your first main phase, mill three cards.
//	 Then you may pay {1} and 3 life. If you do, put a card from
//	 among those cards into your hand."
//
// A two-mana engine that fills a graveyard every turn and, for a
// price, turns the best of the three into a draw. In a deck that
// wants cards in the graveyard the mill is the upside and the
// payment is optional, which is what makes it playable at two mana.
//
// # Three mechanisms, in the order the card prints them
//
//   - "Your FIRST main phase" is the precombat main (CR 505.1a), so
//     the trigger is AtYourPrecombatMain and it fires once a turn on
//     its controller's turn only. A postcombat main phase is not a
//     first main phase and does not fire it again.
//   - The mill has a CONTINUATION, because "those cards" is the set
//     milled, one a replacement exiled instead included (CR 701.17c),
//     and the mill can pause on a prompt, so the list is not knowable
//     on the line after the mill (MillToZone.ThenTail, #893).
//   - "You may pay {1} and 3 life" is an optional cost paid DURING
//     RESOLUTION, which is MayPay.
//
// The {1} and the 3 life are one cost (MayPay.LifeCost): both are paid
// or neither is (CR 118.3), and a player who can't pay 3 life is not
// offered it (CR 119.4, 119.8).
//
// An empty library mills nothing and the offer is still made: "you
// may pay" is not conditional on the mill having found cards, and
// paying into an empty set is a legal (if terrible) choice. Nothing
// is then put into hand, because there is nothing to put.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2acf8e34-9215-4a72-a24f-09d3bdd0083a",
		Name:         "Ripples of Undeath",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourPrecombatMain(ripplesOfUndeathLabel, ripplesOfUndeathMillThenOffer),
		},
	})
}

// ripplesOfUndeathLabel is the stack label of the one printed
// ability.
const ripplesOfUndeathLabel = "Ripples of Undeath — mill three, then you may pay {1} and 3 life"

// ripplesOfUndeathLife is the life half of the optional cost.
const ripplesOfUndeathLife = 3

// ripplesOfUndeathMillThenOffer mills three and hands the milled cards to the optional-cost offer.
func ripplesOfUndeathMillThenOffer(g *game.Game, item *game.StackItem) error {
	return effects.MillToZone{
		Player:   item.Controller,
		N:        3,
		To:       game.ZoneGraveyard,
		ThenTail: effects.NewContext(g, item).ItemTail(ripplesOfUndeathMilled),
	}.Apply(effects.NewContext(g, item))
}

// ripplesOfUndeathOffer asks the controller whether to pay.
func ripplesOfUndeathOffer(ctx *effects.Context, milled []uuid.UUID) error {
	cards := append([]uuid.UUID(nil), milled...)
	return effects.MayPay{
		Chooser:  ctx.Controller(),
		Cost:     "{1}",
		LifeCost: ripplesOfUndeathLife,
		Question: "Ripples of Undeath — pay {1} and 3 life to put one of the milled cards into your hand?",
		Then:     RipplesOfUndeathPaid,
		Carry:    cards,
	}.Apply(ctx)
}

// ripplesOfUndeathTakeOne asks which of the milled cards to keep.
func ripplesOfUndeathTakeOne(ctx *effects.Context, milled []uuid.UUID) error {
	player := ctx.Controller()
	var candidates []uuid.UUID
	for _, id := range milled {
		if effects.StillFindableMilled(ctx.Game, id) {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	// Keyed (#4253): the pick carries the asking item, so a table waiting
	// on it is a restore point.
	effects.QueueReturnPickedToHand(ctx, player, "Ripples of Undeath — put a card from among the milled cards into your hand", candidates)
	return nil
}

// ripplesOfUndeathPaid is the paid half, keyed (#4264): the cards that were milled ride the prompt.
var RipplesOfUndeathPaid = effects.MayPayLifeBranches("pay-unless/ripples-of-undeath-paid-take-one",
	"pay-unless/ripples-of-undeath-take-one", ripplesOfUndeathLife,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error { return ripplesOfUndeathTakeOne(ctx, r.Carry) })

// ripplesOfUndeathMilled is the clause after the mill (#4253 slice 9).
var ripplesOfUndeathMilled = effects.CardTail("ripples-of-undeath/after-mill", func(ctx *effects.Context, o game.TailOutcome) error {

	return ripplesOfUndeathOffer(ctx, o.IDs)
})
