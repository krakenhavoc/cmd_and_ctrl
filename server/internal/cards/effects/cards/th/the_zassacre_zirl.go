package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Zassacre Zirl — Legendary Creature — Human Assassin {5}{B}{B}, 4/4
// (Unknown Event, #6479):
//
//	"When The Zassacre Zirl enters the battlefield, if you cast them,
//	 destroy target commander an opponent controls. If its owner has two or
//	 more commanders, that card stops being a commander.
//	 Whenever another Commander dies, draw a card."
//
// The first ability is an intervening-if on the cast (CR 603.4), read as
// Annie Flash's is. The target is a commander permanent of any type an
// opponent controls. The two-commanders count is the owner's commanders in
// every zone (OwnedCommandersForEffect), read as the ability resolves, so the
// destroyed card counts itself; when there are two or more the destroyed card
// loses the designation (g.StopBeingCommanderForEffect), whether or not it was
// destroyed (the sentence is not an "if you do"). With one commander, the
// owner still gets the usual command-zone choice (CR 903.9a).
//
// "Another Commander" is any commander but this card, whoever owns it, seen
// dying as it left the battlefield for the graveyard (CR 700.4); a commander
// that is returned to the command zone instead did not die.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "089390fe-d521-4d96-8aec-4008a15901f7",
		Name:         "The Zassacre Zirl",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventETB, effects.AllOf(effects.Self, effects.GeologicalAppraiserWasCast),
					"The Zassacre Zirl — destroy target commander an opponent controls; if its owner has two or more commanders, it stops being a commander",
					effects.DestroyCommanderThenMaybeStopBeingOne),
				effects.TargetPermanent("target commander an opponent controls", effects.OpponentControls(), effects.ACommander())),
			effects.On(game.EventLTB, effects.AnotherCommanderDied,
				"The Zassacre Zirl — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
