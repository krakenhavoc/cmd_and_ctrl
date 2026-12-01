package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Raging River — Enchantment {R}{R} (Limited Edition Alpha, S82 OLD batch 905, #5642):
//
//	"Whenever one or more creatures you control attack, each defending player
//	 divides all creatures without flying they control into a "left" pile and
//	 a "right" pile. Then, for each attacking creature you control, choose
//	 "left" or "right." That creature can't be blocked this combat except by
//	 creatures with flying and creatures in a pile with the chosen label."
//
// One trigger per attack declaration of yours (Ancestor Dragon's
// OncePerBatch over attackDeclaredByYou), whose body is the engine's pile
// division (DivideIntoLeftAndRightPiles, #6200, docs/adding-cards.md "Blocks
// decided by piles"). It notes the turn's pile tally when a defending player has
// creatures without flying to divide (#6175).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a2310312-6e1e-4e34-a351-9aef499a810f",
		Name:         "Raging River",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			}, "Raging River — each defending player divides their creatures without flying into left and right piles, then choose a pile for each attacker",
				effects.OldB905RagingRiverDivide())),
		},
	})
}
