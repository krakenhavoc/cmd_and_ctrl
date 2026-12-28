package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Etali, Primal Storm — Legendary Creature — Elder Dinosaur
// {4}{R}{R}, 6/6 (EDHREC rank 269):
//
//	"Whenever Etali attacks, exile the top card of each player's
//	 library, then you may cast any number of spells from among
//	 those cards without paying their mana costs."
//
// Each library's top card is exiled in APNAP order (CR 101.4), one library at
// a time. Etali's controller then casts any number of the spells among them
// while the ability resolves (CR 608.2g, #9256): the resolution_cast prompt
// over the cards, whatever each card's own timing, until they stop. A card not
// cast then stays exiled for good, and a land among them is never offered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "078def07-ae5d-4591-8db6-d156834aab97",
		Name:         "Etali, Primal Storm",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Etali, Primal Storm — exile the top card of each player's library",
				EtaliExileAndOfferCasts),
		},
	})
}

// EtaliExileAndOfferCasts is the trigger body: exile the top card of
// every seat's library, one library at a time in APNAP order (CR 101.4,
// #4268), then offer the casts.
func EtaliExileAndOfferCasts(g *game.Game, item *game.StackItem) error {
	var seats []uuid.UUID
	for _, p := range g.Seats {
		if p != nil {
			seats = append(seats, p.ID)
		}
	}
	ctx := effects.NewContext(g, item)
	return effects.ExileTopEachPlayerThen(ctx, seats, 1, ctx.ItemTail(etaliPrimalStormExiled))
}

// etaliPrimalStormExiled offers the casts once every library has been exiled
// from. An on-disk key: never renamed, never reused.
var etaliPrimalStormExiled = effects.CardTail("etali-primal-storm/offer-casts", func(ctx *effects.Context, o game.TailOutcome) error {
	effects.GrantFreeCasts(ctx.Game, ctx.Controller(), ctx.Source(), "Etali, Primal Storm",
		game.TimingFlash, game.LapseStaysInExile, o.IDs)
	return nil
})
