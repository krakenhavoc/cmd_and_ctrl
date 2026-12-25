package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ikori-All-You-Can-Eat — Plane — Ikoria (Unknown Event playtest, S82 GAP11
// k003, seam S11-03, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, reveal
//	 cards from the top of your library until you reveal a non-Human creature
//	 card. Put that card into your hand. It perpetually gains mutate {4}. Put
//	 the rest on the bottom of your library in a random order.
//	 Whenever chaos ensues, destroy all Humans. They can't be regenerated."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The reveal is
// Evolutionary Leap's run with a non-Human creature card as the hit. The
// gained mutate is a perpetual grant bundle whose SelfAlternativeCosts offer
// is mutate {4} under game.GrantedMutateKey (S11-03): the card offers it to
// itself wherever it is cast from, and a cast claiming it is a mutating
// creature spell targeting a non-Human creature with the same owner
// (CR 702.140a). The grant is made as the card is found, before it moves:
// perpetual changes follow the card into every zone, so it reaches the hand
// with mutate either way. The chaos ability is Damnation's "can't be
// regenerated" sweep over Humans (CR 701.19c).
//
// No simplification.
const ikoriAllYouCanEatGrant = "ikori-all-you-can-eat/mutate"

func ikoriNonHumanCreatureCard(c game.Card) bool {
	return c.IsCreature() && !c.HasSubtypeWord("Human")
}

func ikoriAllYouCanEatReveal(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	player := ctx.Controller()
	run, hit := effects.RevealUntil(ctx, player, ikoriNonHumanCreatureCard, "Ikori-All-You-Can-Eat — reveal until a non-Human creature card")
	if hit != uuid.Nil {
		if err := g.PerpetuallyModifyForEffect(hit, "Ikori-All-You-Can-Eat", game.GrantAbilitiesMod(ikoriAllYouCanEatGrant)); err != nil {
			return err
		}
	}
	return effects.TakeFromLibraryToHand{
		Player: player,
		Cards:  run,
		Match:  func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return hit != uuid.Nil && c.InstanceID == hit },
		All:    true,
		Label:  "Ikori-All-You-Can-Eat — put the revealed card into your hand",
		Key:    effects.TakeRestBottomRandom,
	}.Apply(ctx)
}

func init() {
	effects.Register(effects.Spec{
		OracleID:     "84f94351-0400-4a67-affa-a4d348ef88c5",
		Name:         "Ikori-All-You-Can-Eat",
		Completeness: effects.CompletenessFull,
		// "Whenever chaos ensues, destroy all Humans": a wipe of one
		// creature type (ADR 0126).
		Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}},
		Grants: []effects.AbilityGrant{{
			Key:                  ikoriAllYouCanEatGrant,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{effects.GrantedMutate("{4}")},
			Text:                 "Mutate {4}",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Ikori-All-You-Can-Eat — reveal until a non-Human creature card; put it into your hand, it perpetually gains mutate {4}",
				ikoriAllYouCanEatReveal),
			effects.TriggerWithSweep(effects.WheneverChaosEnsues("Ikori-All-You-Can-Eat — destroy all Humans; they can't be regenerated",
				func(g *game.Game, item *game.StackItem) error {
					return effects.DestroyAllMatching{Match: effects.Subtype("Human"), CantBeRegenerated: true}.Apply(effects.NewContext(g, item))
				}), game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}),
		},
	})
}
