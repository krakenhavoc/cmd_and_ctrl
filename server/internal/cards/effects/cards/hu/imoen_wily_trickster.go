package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imoen, Wily Trickster — Legendary Creature — Human Rogue Wizard {1}{U}{U}, 3/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized
// Imoen, Trickster Friend (S7-07):
//
//	"Imoen, Wily Trickster can't be blocked. / Whenever Imoen deals combat
//	 damage to a player, you may exile an instant or sorcery card from your
//	 graveyard. When you do, tap target creature an opponent controls. That
//	 creature doesn't untap during its controller's next untap step."
//
// The exile is an optional payment (MayPay) with an instant branch and a
// sorcery branch, each offered only when it can be paid (CR 118.3).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a5c74b7b-1a45-475d-b819-41c39b11af31",
		Name:         "Imoen, Wily Trickster",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Triggered: []game.TriggeredAbility{
			effects.ImoenCombatDamage("Imoen, Wily Trickster", "tap target creature an opponent controls", effects.ImoenWilyTap),
		},
	})
}
