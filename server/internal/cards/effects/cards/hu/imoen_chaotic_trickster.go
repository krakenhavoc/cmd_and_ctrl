package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imoen, Chaotic Trickster — Legendary Creature — Human Rogue Wizard {1}{U}{R}, 3/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized
// Imoen, Trickster Friend (S7-07):
//
//	"Imoen, Chaotic Trickster can't be blocked. / Whenever Imoen deals
//	 combat damage to a player, you may exile an instant or sorcery card
//	 from your graveyard. If you do, Imoen deals 2 damage to each opponent."
//
// The exile is an optional payment (MayPay) with an instant branch and a
// sorcery branch, each offered only when it can be paid (CR 118.3).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "430271b3-b89d-48aa-8def-6c37e746126f",
		Name:         "Imoen, Chaotic Trickster",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Triggered: []game.TriggeredAbility{
			effects.ImoenCombatDamage("Imoen, Chaotic Trickster", "Imoen deals 2 damage to each opponent", effects.ImoenChaoticDamage),
		},
	})
}
