package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bladewing's Thrall — Creature — Zombie {2}{B}{B}, 3/3 (Scourge, S82
// older-set gap d025, #5608):
//
//	"This creature has flying as long as you control a Dragon.
//	 When a Dragon enters, you may return this card from your graveyard to
//	 the battlefield."
//
// Pterodon Knight's conditional flying, and a trigger that works from the
// graveyard only (CR 113.6) on any Dragon creature entering under any
// player's control, Dragon Breath's watch. The return is optional and happens
// only if the card is still in the graveyard as the trigger resolves.
//
// No simplification.
func init() {
	trigger := effects.Optional(effects.On(game.EventETB, effects.OldD025ADragonEnters,
		"Bladewing's Thrall — you may return this card from your graveyard to the battlefield",
		effects.OldD025ReturnThisFromGraveyardToBattlefield),
		"Bladewing's Thrall — return it to the battlefield?")
	trigger.Zones = []game.ZoneKind{game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:     "f068a0f3-48bc-4d5d-be79-c23c0be11c27",
		Name:         "Bladewing's Thrall",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.KeywordGrant(effects.SelfWhileYouControlA(effects.Subtype("Dragon")), "flying"),
		},
		Triggered: []game.TriggeredAbility{trigger},
	})
}
