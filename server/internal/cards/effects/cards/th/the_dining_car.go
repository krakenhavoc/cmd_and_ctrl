package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Dining Car — Plane — Spacecraft (Doctor Who, S82 #5473):
//
//	"When you planeswalk to The Dining Car, each player creates a Food token.
//	 Sixty-Six Seconds — At the beginning of your upkeep, sacrifice a
//	 creature with the least toughness among creatures you control. Then
//	 investigate.
//	 Whenever chaos ensues, activated abilities of artifact tokens you
//	 control cost {2} less to activate this turn."
//
// A plane (ADR 0216 §6). The planeswalk trigger gives every player a Food,
// in turn order from the active player (Party Dude's helper). Sixty-Six
// Seconds is the planar controller's upkeep (CR 901.6): they sacrifice one
// of their creatures with the least toughness as the ability resolves (a
// choice among those tied), then investigate whether or not they had a
// creature to sacrifice. The chaos ability is a timed rule for the turn
// (game.ModArtifactTokenAbilitiesCostLess): every activated ability of an
// artifact token the planar controller controls costs {2} less, generic
// mana only (CR 601.2f), including a token created later that turn; it
// outlives the plane being planeswalked away from.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7099883d-0a4b-47ae-bff8-a96efa7a3a9a",
		Name:         "The Dining Car",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("The Dining Car — each player creates a Food token", effects.AvB30cEachPlayerCreatesAFood),
			// #8155: an edict on the upkeep's player, the planar controller.
			effects.TriggerEdictOf(game.EdictEventActor, effects.AtYourUpkeep("Sixty-Six Seconds — The Dining Car: sacrifice a creature with the least toughness among creatures you control, then investigate",
				theDiningCarSixtySixSeconds)),
			effects.WheneverChaosEnsues("The Dining Car — activated abilities of artifact tokens you control cost {2} less to activate this turn",
				func(g *game.Game, item *game.StackItem) error {
					g.RegisterScopedRuleEffectForEffect(item.SourceCardID, game.ScopeGame, item.Controller,
						[]game.Mod{game.ArtifactTokenAbilitiesCostLessMod(item.Controller, 2)}, g.UntilEndOfTurnDuration(),
						"The Dining Car — activated abilities of artifact tokens you control cost {2} less this turn")
					return nil
				}),
		},
	})
}

// theDiningCarSixtySixSeconds is the upkeep sacrifice, then investigate.
func theDiningCarSixtySixSeconds(g *game.Game, item *game.StackItem) error {
	if len(effects.PermanentsControlledByMatching(g, item.Controller, theDiningCarLeastToughness)) == 0 {
		return effects.Investigate{N: 1}.Apply(effects.NewContext(g, item))
	}
	return effects.MustSacrificeOne(g, item, "Sixty-Six Seconds — sacrifice a creature with the least toughness among creatures you control",
		theDiningCarLeastToughness, theDiningCarThenInvestigate)
}

// theDiningCarThenInvestigate is "Then investigate" once the creature is
// gone. An on-disk key: never renamed, never reused.
var theDiningCarThenInvestigate = effects.RegisterSacrificedOne("the-dining-car/then-investigate", func(ctx *effects.Context, _ uuid.UUID) error {
	return effects.Investigate{N: 1}.Apply(ctx)
})

// theDiningCarLeastToughness is "a creature with the least toughness among
// creatures you control": a creature of `you`'s, and none of theirs has
// less toughness.
func theDiningCarLeastToughness(g *game.Game, you uuid.UUID, c game.Card) bool {
	if !c.IsCreature() || c.Controller != you {
		return false
	}
	t := c.CurrentToughness()
	for _, other := range g.BattlefieldCardsForEffect() {
		if other.Controller == you && other.IsCreature() && other.CurrentToughness() < t {
			return false
		}
	}
	return true
}
