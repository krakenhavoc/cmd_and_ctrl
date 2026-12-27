package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Giggling Skitterspike — Artifact Creature — Toy {4}, 1/1 (Duskmourn
// Commander, #5368):
//
//	"Indestructible
//	 Whenever this creature attacks, blocks, or becomes the target of a
//	 spell, it deals damage equal to its power to each opponent.
//	 {5}: Monstrosity 5."
//
// One printed trigger, one row, watching attack, block and becomes-target.
// "Of a spell" is read off the stack (SelfTargetedByASpell), so an ability
// that targets it does not fire. The damage is the power the creature has
// as the trigger resolves, its last-known power if it has left (CR 608.2h),
// dealt as one damage instance to each opponent. Monstrosity is the shared
// constructor.
//
// The damage is effects.ThisDealsDamageEqualToItsPowerToEachOpponent, which
// declares its footprint (#8659): a batch beside it that touches neither the
// Skitterspike nor a player's life doesn't ask for an order.
//
// The declared Purpose is the attack's firing (#7638), which a bot reads
// into its own attack, and the target's (TargetPunish, #9045), which a bot
// charges to a spell it would aim at the Skitterspike. Nothing reads the
// block's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ca02cb31-9850-48bf-bc8d-ed86a4d4d4f7",
		Name:            "Giggling Skitterspike",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"indestructible"},
		Activated:       []effects.ActivatedAbility{effects.Monstrosity(effects.ManaCost("{5}"), 5)},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock, game.EventBecomesTarget},
				func(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
					return effects.AttackDeclared(ev, source) || effects.SelfBlocksOnce(ev, source) || effects.SelfTargetedByASpell(ev, source, c, g)
				},
				"Giggling Skitterspike — damage equal to its power to each opponent",
				effects.Do(effects.ThisDealsDamageEqualToItsPowerToEachOpponent{})), game.Purpose{Fires: game.FiresSelfAttacks, DamageEachOpponentPower: true,
				TargetPunish: &game.TargetPunish{DamageSourcePower: true, Hits: game.PunishEachOpponent, SpellsOnly: true}}),
		},
	})
}
