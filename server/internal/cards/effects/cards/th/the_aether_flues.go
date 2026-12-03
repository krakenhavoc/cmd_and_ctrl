package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Aether Flues — Plane — Iquatana (March of the Machine Commander, S82
// gap7 f004, #6479):
//
//	"When you planeswalk to The Aether Flues and at the beginning of your
//	 upkeep, you may sacrifice a creature. If you do, reveal cards from the
//	 top of your library until you reveal a creature card, put that card
//	 onto the battlefield, then shuffle all other cards revealed this way
//	 into your library.
//	 Whenever chaos ensues, you may put a creature card from your hand onto
//	 the battlefield."
//
// A plane (ADR 0216 §6). The first ability is one trigger with two
// conditions; the planar controller is asked whether to sacrifice a
// creature (not asked with none, CR 118.3), and only a sacrifice made
// sends them digging (Polymorph's reveal, the rest shuffled back). The
// chaos ability (CR 311.7) is an optional put from hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8eb442a9-5e61-4e2e-983d-b49b04be2575",
		Name:         "The Aether Flues",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("The Aether Flues — you may sacrifice a creature; if you do, reveal until a creature card and put it onto the battlefield",
				effects.F004AetherFluesOffer),
			effects.WheneverChaosEnsues("The Aether Flues — you may put a creature card from your hand onto the battlefield",
				effects.Do(effects.PutFromHandOntoBattlefield{Match: effects.Creature(), Optional: true,
					Label: "The Aether Flues — you may put a creature card from your hand onto the battlefield"})),
		},
	})
}
