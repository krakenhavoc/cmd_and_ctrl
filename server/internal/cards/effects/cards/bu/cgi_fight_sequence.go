package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CGI Fight Sequence — Enchantment {R} (Unknown Event, S82 gap7 f053,
// #6479):
//
//	"At the beginning of your upkeep, sacrifice this enchantment unless you
//	 sacrifice a Treasure token.
//	 Whenever you attack, target attacking creature you control fights
//	 target creature defending player controls."
//
// "Whenever you attack" is one trigger per attack declaration (OncePerBatch,
// Adeline's shape). Defending player is the player the first target is
// attacking: the second clause's relation to it is judged when the ability
// is put on the stack and again as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "14ddc8a6-479e-46db-804b-9849b309eb65",
		Name:         "CGI Fight Sequence",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("CGI Fight Sequence — sacrifice this enchantment unless you sacrifice a Treasure token",
				effects.SacrificeThisUnlessYouSacrificeATreasureToken("CGI Fight Sequence")),
			effects.OncePerBatch(effects.Targeting(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, "CGI Fight Sequence — target attacking creature you control fights target creature defending player controls",
				effects.SlotZeroFightsSlotOne),
				effects.Clauses(
					effects.TargetCreature("target attacking creature you control", effects.YouControl(), effects.B41Attacking()),
					effects.ControlledByDefendingPlayerOfTarget(effects.TargetCreature("target creature defending player controls"), 0),
				))),
		},
	})
}
