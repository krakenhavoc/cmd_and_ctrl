package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imoen, Wise Trickster — Legendary Creature — Human Rogue Wizard {1}{G}{U}, 3/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized
// Imoen, Trickster Friend (S7-07):
//
//	"Imoen, Wise Trickster can't be blocked. / Whenever Imoen deals combat
//	 damage to a player, you may exile an instant or sorcery card from your
//	 graveyard. If you do, draw a card and you may play an additional land
//	 this turn."
//
// The exile is an optional payment (MayPay) with an instant branch and a
// sorcery branch, each offered only when it can be paid (CR 118.3).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42d673ed-8398-4290-b43a-1ef753206c6c",
		Name:         "Imoen, Wise Trickster",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Triggered: []game.TriggeredAbility{
			effects.ImoenCombatDamage("Imoen, Wise Trickster", "draw a card and you may play an additional land this turn", effects.ImoenWiseDrawAndLand),
		},
	})
}
