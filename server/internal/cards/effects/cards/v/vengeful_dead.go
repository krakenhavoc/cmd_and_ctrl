package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vengeful Dead — Creature — Zombie {3}{B}, 3/2:
//
//	"Whenever this creature or another Zombie dies, each opponent loses
//	 1 life."
//
// "Another Zombie" is anyone's: an opponent's Zombie dying drains the
// table too. Whether the creature that died was a Zombie is its
// last-known subtypes (leftAsSubtype, CR 603.10a), so a changeling
// counts. The Vengeful Dead itself counts whatever its types were, as
// "this creature" says; it sees its own death by the leaves-the-
// battlefield look-back (CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "277c8ee9-0157-4e45-96ad-1b67716955ee",
		Name:         "Vengeful Dead",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggerWithPurpose(effects.On(game.EventLTB, thisOrAnotherZombieDied,
				"Vengeful Dead — each opponent loses 1 life", effects.Do(effects.EachOpponentLosesLife{N: 1})),
				game.Purpose{DeathPayoff: true})),
		},
	})
}

// thisOrAnotherZombieDied is "this creature or another Zombie dies".
func thisOrAnotherZombieDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	dead, ok := effects.DiedCreature(ev, g)
	if !ok {
		return false
	}
	return ev.CardID == source.InstanceID || effects.LeftAsSubtype(ev, dead, source.TextSubtype("Zombie"))
}
