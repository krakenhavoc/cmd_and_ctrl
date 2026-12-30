package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Satya, Aetherflux Genius — Legendary Creature — Human Artificer
// {1}{U}{R}{W}, 3/5 (Modern Horizons 3 Commander, #5948):
//
//	"Menace, haste
//	 Whenever Satya attacks, create a tapped and attacking token that's a
//	 copy of up to one other target nontoken creature you control. You get
//	 {E}{E} (two energy counters). At the beginning of the next end step,
//	 sacrifice that token unless you pay an amount of {E} equal to its
//	 mana value."
//
// "Up to one" means the trigger goes on the stack with no target and still
// gives the energy. The copy enters tapped and attacking whatever its
// controller chooses as the trigger resolves, asked when there is more than
// one thing to attack (CR 508.4, #9067); it was never declared as an
// attacker, so attack triggers do not fire for it. The
// energy comes first, so it can pay for the token that same turn. At the
// next end step (of any turn) a delayed trigger asks for energy equal to
// the token's mana value as it resolves and sacrifices the token unless it
// is paid (CR 118.12); a copy of a creature with mana value 0 costs
// nothing.
//
// The clause is Beneficial (#6572, #7822): the copy takes nothing from
// the creature it copies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ce8af7dd-49df-4419-9776-4157efc60b0f",
		Name:            "Satya, Aetherflux Genius",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", "haste"},
		Purpose:         game.Purpose{Energy: 2},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventAttack},
			AppliesTo: effects.ThisAttacked,
			Key:       "Satya, Aetherflux Genius — create a tapped and attacking token copy; you get {E}{E}",
			Targets: effects.Beneficial(effects.Another(effects.TargetCreature("up to one other target nontoken creature you control",
				effects.YouControl(), effects.Not(effects.IsTokenPredicate())).WithCount(0, 1))),
			Effect: effects.Do(effects.AttackingCopyOfTargetAndEnergy{N: 2, Name: "Satya, Aetherflux Genius", Then: satyaTokenMade}),
			// #7381: declared, so the bot sees what the copy's entry does.
			// #10293: and the {E}{E} an attack gives before a Razorfield
			// Ripper's +X/+X counts it.
			Purpose: game.Purpose{Fires: game.FiresSelfAttacks, CopiesCreature: &game.CopiesCreature{Nontoken: true}, Energy: 2},
		}},
	})
}

// satyaTokenMade is the energy and the end-step sacrifice once the token
// is made. An on-disk key: never renamed, never reused.
var satyaTokenMade = effects.AttackingCopyThenEnergy("attacking-tokens/satya-aetherflux-genius-energy-and-sacrifice",
	"Satya, Aetherflux Genius — sacrifice the token unless you pay {E} equal to its mana value", effects.GapB45SatyaSacrificeBody)
