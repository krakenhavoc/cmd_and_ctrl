package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tecton, Malignant Ruin — Legendary Creature — Elemental Kraken {6}{B}{B},
// 5/5 (NAU, S82 gap batch e002, #6479):
//
//	"Fathomless descent — This spell costs {1} less to cast for each permanent
//	 card in your graveyard.
//	 Menace, deathtouch
//	 Whenever you sacrifice another permanent, draw a card."
//
// The reduction is Bedlam Reveler's self cost modifier counting descend's
// permanent cards (CR 110.4) in the caster's graveyard; it only lowers the
// generic part. The trigger is one draw per permanent sacrificed (an
// EventSacrifice with its controller as actor, fired before the zone move),
// and not for Tecton itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2ffc69c3-04bf-4f28-8739-fffd13350300",
		Name:            "Tecton, Malignant Ruin",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", "deathtouch"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int {
				if q.Game == nil {
					return 0
				}
				return effects.PermanentCardsInGraveyard(q.Game, q.Controller)
			}, "Fathomless descent — This spell costs {1} less to cast for each permanent card in your graveyard."),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventSacrifice && ev.Actor == source.Controller && ev.CardID != source.InstanceID
			}, "Tecton, Malignant Ruin — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
