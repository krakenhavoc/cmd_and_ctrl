package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oath of Lim-Dûl — Enchantment {3}{B} (Ice Age, S82 OLD batch 836, #5636):
//
//	"Whenever you lose life, for each 1 life you lost, sacrifice a permanent
//	 other than this enchantment unless you discard a card. (Damage dealt to
//	 you causes you to lose life.)
//	 {B}{B}: Draw a card."
//
// The life-loss trigger is Lich's Mastery's: S22PlayerLostLife over both
// shapes a life loss takes, the amount captured as it triggers (infect
// damage loses no life and triggers nothing, CR 702.90b). As it resolves,
// its controller answers one question per point lost, one at a time
// (SacrificeUnlessDiscardRepeat): discard a card, or sacrifice a permanent
// other than this one (CR 118.12a). With an empty hand the sacrifice happens
// without a question; with neither a card nor another permanent, that point
// does nothing.
//
// No simplification.
func init() {
	effects.RegisterSacrificeUnlessDiscard(oathOfLimDulRepeat, "oath-of-lim-dul")
	effects.Register(effects.Spec{
		OracleID:     "64e163c2-2378-4e4c-aefe-5e0d2fd19988",
		Name:         "Oath of Lim-Dûl",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventChangeLife, game.EventDealDamage},
			Key:     oathOfLimDulLabel,
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.S22PlayerLostLife(ev, source.Controller, g)
				return ok
			},
			// The life lost is a fact of the moment the ability triggered
			// (ADR 0041 P9).
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, oathOfLimDulLabel)
				item.Params.Amount, _ = effects.S22PlayerLostLife(ev, source.Controller, g)
				return item
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return oathOfLimDulRepeat.Start(effects.NewContext(g, item), item.Params.Amount)
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}{B}: Draw a card.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{B}{B}"),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}

const oathOfLimDulLabel = "Oath of Lim-Dûl — for each 1 life you lost, sacrifice a permanent other than this enchantment unless you discard a card"

// oathOfLimDulRepeat is the printed question, the Oath itself left out.
var oathOfLimDulRepeat = effects.SacrificeUnlessDiscardRepeat{Name: "Oath of Lim-Dûl", OtherThanSource: true}
