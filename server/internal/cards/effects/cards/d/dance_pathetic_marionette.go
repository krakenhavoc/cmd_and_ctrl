package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dance, Pathetic Marionette — Scheme (Archenemy: Nicol Bolas, GAP7 batch f218,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent reveals cards from the
//	 top of their library until they reveal a creature card. Choose one of the
//	 revealed creature cards and put it onto the battlefield under your control.
//	 Put all other cards revealed this way into their owners' graveyards."
//
// Each opponent, in APNAP order, reveals until a creature card (a token is
// never one, CR 108.2), the cards staying on top of their library. The
// archenemy then must choose one of the revealed creature cards, from any
// opponent's reveal, which enters under their control (CR 110.2); every other
// card revealed this way, creature or not, goes to its owner's graveyard. With
// no creature revealed anywhere nothing is chosen and everything revealed goes
// to the graveyards.
//
// No simplification.
func init() {
	const name = "Dance, Pathetic Marionette"
	effects.Register(effects.Spec{
		OracleID:     "06549c83-0777-44c7-baca-b167b650b714",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — each opponent reveals until a creature card; choose one and put it onto the battlefield under your control; the rest go to graveyards",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var revealed, hits []uuid.UUID
					for _, seat := range effects.ApnapLivingSeats(g) {
						if !g.IsOpponent(item.Controller, seat) {
							continue
						}
						run, hit := effects.RevealUntil(ctx, seat, func(c game.Card) bool { return c.IsCreature() }, name+" — reveal until a creature card")
						revealed = append(revealed, run...)
						if hit != uuid.Nil {
							hits = append(hits, hit)
						}
					}
					if len(hits) == 0 {
						return dancePatheticMarionetteToGraveyards(ctx, revealed, uuid.Nil)
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:     item.Controller,
						Source:      item.SourceCardID,
						Question:    name + " — choose a revealed creature card to put onto the battlefield under your control",
						Destination: game.ChooseOntoBattlefield, // #8329
						Cards:       hits,
						Min:         1,
						Max:         1,
						ThenKey:     dancePatheticMarionettePicked,
						Carry:       revealed,
						Asked:       game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}

// dancePatheticMarionettePicked puts the chosen creature card onto the
// battlefield under the archenemy's control, then the rest of the revealed
// cards (the prompt's Carry) into their owners' graveyards. An on-disk key.
var dancePatheticMarionettePicked = effects.AskedPick("choose-cards/dance-pathetic-marionette-picked", func(ctx *effects.Context, r game.CardsChosen) error {
	picked := uuid.Nil
	if len(r.Picked) > 0 {
		picked = r.Picked[0]
		if err := effects.PutCardsFromZoneTogether(ctx, game.ZoneLibrary, []uuid.UUID{picked}, ctx.Controller(), false); err != nil {
			return err
		}
	}
	return dancePatheticMarionetteToGraveyards(ctx, r.Carry, picked)
})

// dancePatheticMarionetteToGraveyards puts every revealed card but `except`
// that is still in its owner's library into that owner's graveyard.
func dancePatheticMarionetteToGraveyards(ctx *effects.Context, revealed []uuid.UUID, except uuid.UUID) error {
	for _, id := range revealed {
		if id == except {
			continue
		}
		if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneLibrary {
			continue
		}
		if err := ctx.Game.PutIntoGraveyardForEffect(id); err != nil {
			return err
		}
	}
	return nil
}
