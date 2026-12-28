package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shapeshifter's Marrow — Enchantment {2}{U}{U} (Future Sight, #5594):
//
//	"At the beginning of each opponent's upkeep, that player reveals the top
//	 card of their library. If it's a creature card, the player puts the card
//	 into their graveyard and this enchantment becomes a copy of that card.
//	 (If it does, it loses this ability.)"
//
// The upkeep's player reveals the top card of their own library (Putrid
// Cyclops's reveal, read off the library). A creature card is put into
// that player's graveyard (not milled), and if it got there the Marrow
// becomes a copy of it with no end (a CR 707.2 copy effect, CR 611.2a;
// Unstable Shapeshifter's duration): the copy's copiable values replace the Marrow's, so the trigger
// is gone with them, as the reminder says. Anything else stays on top. A
// Marrow that has left the battlefield by resolution copies nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a5a2d17d-5759-46fb-8e44-694bd3b72f5d",
		Name:         "Shapeshifter's Marrow",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachOpponentsUpkeep("Shapeshifter's Marrow — that player reveals the top card of their library; a creature card goes to their graveyard and this becomes a copy of it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					who := effects.TriggeringActor(item)
					if who == uuid.Nil {
						return nil
					}
					var revealed []uuid.UUID
					if err := (effects.RevealTopOfLibrary{Player: who, N: 1, Reason: "Shapeshifter's Marrow — reveal the top card of your library", Revealed: &revealed}).Apply(ctx); err != nil || len(revealed) == 0 {
						return err
					}
					card := revealed[0]
					c, ok := g.LookupCardForEffect(card)
					if !ok || !c.IsCreature() {
						return nil
					}
					if err := g.PutCardsIntoGraveyardKeyedForEffect(revealed, game.KeyedTail{}); err != nil {
						return err
					}
					if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneGraveyard || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.BecomeCopy{
						Targets:  []uuid.UUID{item.SourceCardID},
						Of:       card,
						Duration: effects.CopyIndefinite,
						Label:    "Shapeshifter's Marrow — becomes a copy of that card",
					}.Apply(ctx)
				}),
		},
	})
}
