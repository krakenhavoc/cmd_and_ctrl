package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cauldron of Essence — Artifact {1}{B}{G} (EDHREC rank 2345):
//
//	"Whenever a creature you control dies, each opponent loses 1 life
//	 and you gain 1 life.
//	 {1}{B}{G}, {T}, Sacrifice a creature: Return target creature
//	 card from your graveyard to the battlefield. Activate only as a
//	 sorcery."
//
// A Blood Artist that recurs. The drain is Zulaport Cutthroat's body
// on a "creature you control dies" condition read post-move (the
// Cauldron is not a creature, so there is no self case). The
// reanimation is a CR 602 activated ability at sorcery speed whose
// sacrifice is paid at announce, so the sacrificed creature's own
// drain trigger sits ABOVE the ability and resolves first. The
// engine validates the target before it pays the cost (CR 601.2c
// before 601.2h), so the creature being sacrificed is not yet in the
// graveyard when the target is picked and cannot be its own
// reanimation target — exactly as in paper. The card returns under
// its owner's control; "from your graveyard" means the controller
// owns it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a2f8cde8-bf7b-4234-89f0-a95f9dc937e3",
		Name:         "Cauldron of Essence",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggerWithPurpose(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B22CreatureYouControlDied(ev, source, g)
			}, "Cauldron of Essence — each opponent loses 1 life and you gain 1 life", effects.Do(effects.EachOpponentLosesLife{N: 1}, effects.GainLife{Amount: 1})),
				game.Purpose{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{1}{B}{G}, {T}, Sacrifice a creature: Return target creature card from your graveyard to the battlefield.",
			Cost:         effects.Plus(effects.ManaCost("{1}{B}{G}"), effects.TapCost(), effects.SacrificeACreature()),
			Targets:      effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn()),
			Purpose:      effects.ForTargets(effects.Reanimates(0)), // #6699
			SorcerySpeed: true,
			Effect:       effects.ReturnFirstLegalGraveyardTargetToBattlefield,
		}},
	})
}
