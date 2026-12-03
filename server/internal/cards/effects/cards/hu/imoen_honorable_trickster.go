package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imoen, Honorable Trickster — Legendary Creature — Human Rogue Wizard {1}{W}{U}, 3/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized
// Imoen, Trickster Friend (S7-07):
//
//	"Imoen, Honorable Trickster can't be blocked. / Whenever Imoen deals
//	 combat damage to a player, you may exile an instant or sorcery card
//	 from your graveyard. If you do, put a +1/+1 counter on each creature
//	 you control."
//
// The exile is an optional payment (MayPay) with an instant branch and a
// sorcery branch, each offered only when it can be paid (CR 118.3).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "819a5b59-0bc1-4b76-b5fb-41626183218f",
		Name:         "Imoen, Honorable Trickster",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Triggered: []game.TriggeredAbility{
			effects.ImoenCombatDamage("Imoen, Honorable Trickster", "put a +1/+1 counter on each creature you control", effects.ImoenHonorableCounters),
		},
	})
}
