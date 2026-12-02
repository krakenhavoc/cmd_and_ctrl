package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pitchstone Wall — Creature — Wall {2}{R}, 2/5 (Torment, #5612):
//
//	"Defender
//	 Whenever you discard a card, you may sacrifice this creature. If you
//	 do, return the discarded card from your graveyard to your hand."
//
// One trigger per discard. The sacrifice is optional and made as the
// trigger resolves; "if you do" runs only when the Wall really left
// (SacrificeThisThen). The card returns only if it is still the object
// that was discarded (CR 400.7), still in the graveyard.
//
// No simplification.
func init() {
	const label = "Pitchstone Wall — sacrifice it to return the discarded card"
	then := effects.SacrificeThisThen("then/pitchstone-wall-return", func(ctx *effects.Context) error {
		item := ctx.Item
		if item == nil || item.Trigger == nil {
			return nil
		}
		id := item.Trigger.Event.CardID
		if !effects.DiscardedCardStillInGraveyard(ctx.Game, item, id) {
			return nil
		}
		return effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}.Apply(ctx)
	})
	t := effects.On(game.EventDiscardCard, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return effects.DiscardedByYou(ev, source)
	}, label, then)
	t.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Pitchstone Wall — sacrifice it to return the discarded card to your hand?"}
	effects.Register(effects.Spec{
		OracleID:        "da6a9a2e-7bed-46d7-b7dc-18d4a220b81e",
		Name:            "Pitchstone Wall",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
