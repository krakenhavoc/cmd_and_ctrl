package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Imoen, Occult Trickster — Legendary Creature — Human Rogue Wizard {1}{U}{B}, 3/2
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f138, #6479), a specialized
// Imoen, Trickster Friend (S7-07):
//
//	"Imoen, Occult Trickster can't be blocked. / Whenever Imoen deals
//	 combat damage to a player, you may exile an instant or sorcery card
//	 from your graveyard. If you do, create a 2/2 black Zombie creature
//	 token."
//
// The exile is an optional payment (MayPay) with an instant branch and a
// sorcery branch, each offered only when it can be paid (CR 118.3).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38528c64-ede7-4b6e-b55a-5a3342e34c68",
		Name:         "Imoen, Occult Trickster",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBeBlocked)},
		Triggered: []game.TriggeredAbility{
			effects.ImoenCombatDamage("Imoen, Occult Trickster", "create a 2/2 black Zombie creature token", effects.ImoenOccultZombie),
		},
	})
}
