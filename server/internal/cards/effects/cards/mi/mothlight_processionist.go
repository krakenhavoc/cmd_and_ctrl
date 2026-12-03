package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mothlight Processionist — Creature — Human Cleric {1}{W}, 2/2 (Year of
// Duskmourn, Arena Alchemy; #6479):
//
//	"Enchantment spells you cast have convoke.
//	 Eerie — Whenever an enchantment you control enters and whenever you fully
//	 unlock a Room, conjure a card named Mothlight Processionist into your hand.
//	 Discard that card at the beginning of the next end step."
//
// The first line is a granted convoke tap cost over your enchantment spells
// (CR 702.51). Eerie is the shared two-condition trigger (Eerie): it conjures
// the Processionist into the hand and schedules a delayed trigger that names
// that object and its epoch (CR 603.7c, 400.7): at the next end step it
// discards the card only if it is still in its owner's hand as the same object,
// so a card cast or returned in the meantime is left alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "46f646ad-1d61-4cd5-b06d-0c0f7d608a5f",
		Name:         "Mothlight Processionist",
		Completeness: effects.CompletenessFull,
		GrantedTapCosts: []game.GrantedTapCost{effects.SpellsYouCastHaveConvoke(
			"Enchantment spells you cast have convoke.", effects.SpellIs(effects.Enchantment()))},
		Triggered: []game.TriggeredAbility{
			effects.Eerie("Mothlight Processionist — conjure a card named Mothlight Processionist into your hand; discard it at the beginning of the next end step",
				effects.Do(effects.CheckConjure("Mothlight Processionist", effects.Conjure{
					Names: []string{"Mothlight Processionist"}, Zone: game.ZoneHand, ThenTail: mothlightProcessionistDiscardLater,
				}))),
		},
	})
}

// mothlightProcessionistDiscardLater schedules the discard of the conjured card.
// An on-disk key: never renamed, never reused.
var mothlightProcessionistDiscardLater = effects.CardTail("conjure/mothlight-processionist-discard-later", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	id := o.IDs[0]
	return effects.ScheduleDelayedTrigger{
		Label:  "Mothlight Processionist — discard the conjured Mothlight Processionist",
		Cards:  []uuid.UUID{id},
		Params: game.EffectParams{Amount: ctx.Game.ObjectEpochForEffect(id)},
		Body:   mothlightProcessionistDiscardBody,
	}.Apply(ctx)
})

// mothlightProcessionistDiscardBody discards that card if it is still the same
// object in its owner's hand. An on-disk key: never renamed, never reused.
var mothlightProcessionistDiscardBody = game.SimpleDelayedBody("conjure/mothlight-processionist-discard", func(g *game.Game, item *game.StackItem) error {
	for _, t := range item.Targets {
		z := g.FindCardZoneForEffect(t.ID)
		if z == nil || z.Kind != game.ZoneHand || z.Owner != item.Controller || g.ObjectEpochForEffect(t.ID) != item.Params.Amount {
			continue
		}
		return g.DiscardCardsKeyedForEffect(item.Controller, []uuid.UUID{t.ID}, item.SourceCardID, game.KeyedTail{})
	}
	return nil
})
