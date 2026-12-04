package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mephidross Slime — Creature — Phyrexian Ooze {1}{B}{G}, 3/3 (Alchemy:
// Phyrexia, S82 GAP7 f128, #6479):
//
//	"Trample
//	 When Mephidross Slime dies, conjure a card named Mephidross Slime into
//	 your graveyard. Perpetually double the power and toughness of Mephidross
//	 Slime and that card, then shuffle them into their owner's library."
//
// The conjure puts a new card in the graveyard (a record in conjurable_cards.go,
// itself a catalog card). Then each card that is in the graveyard (the dying
// Slime only if it is still that object there, CR 400.7) perpetually gets +P/+T
// equal to its own power and toughness, as it stands in the graveyard, which
// doubles it, and the cards are shuffled into their owner's library together.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "36979d7e-81fd-4e23-ac7f-8411524e417a",
		Name:            "Mephidross Slime",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Mephidross Slime — conjure a card named Mephidross Slime into your graveyard; perpetually double the power and toughness of both, then shuffle them into their owner's library",
				effects.Do(effects.CheckConjure("Mephidross Slime", effects.Conjure{Names: []string{"Mephidross Slime"}, Zone: game.ZoneGraveyard, ThenTail: mephidrossSlimeDoubled}))),
		},
	})
}

// mephidrossSlimeDoubled is the rest of the clause, told the conjured card.
// An on-disk key: never renamed, never reused.
var mephidrossSlimeDoubled = effects.CardTail("mephidross-slime/double-and-shuffle", func(ctx *effects.Context, o game.TailOutcome) error {
	var ids []uuid.UUID
	if effects.DiedCardStillInGraveyard(ctx, ctx.Source()) {
		ids = append(ids, ctx.Source())
	}
	ids = append(ids, o.IDs...)
	var landed []uuid.UUID
	for _, id := range ids {
		z := ctx.Game.FindCardZoneForEffect(id)
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		ch := c.Effective()
		if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(ch.Power, ch.Toughness)); err != nil {
			return err
		}
		landed = append(landed, id)
	}
	if len(landed) == 0 {
		return nil
	}
	return ctx.Game.TuckCardsToLibraryKeyedForEffect(landed, game.TuckOptions{}, game.KeyedTail{Ref: effects.ThenShuffle, Player: ctx.Controller()})
})
