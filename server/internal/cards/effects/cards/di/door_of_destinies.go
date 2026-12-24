package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Door of Destinies — Artifact for {4}:
//
//	"As this artifact enters, choose a creature type.
//	 Whenever you cast a spell of the chosen type, put a charge
//	 counter on this artifact.
//	 Creatures you control of the chosen type get +1/+1 for each
//	 charge counter on this artifact."
//
// Three clauses, three different mechanisms, which is why it is the
// second card in this sprint rather than the tenth: the CR 614.12
// choice, a cast trigger keyed to that choice, and a scaling anthem
// that reads counters off its own source.
//
// The trigger says "a spell of the chosen type", not "a CREATURE
// spell" — Kindred (Tribal) cards count, and a Kindred Instant naming
// the chosen type really does grow the Door. HasSubtype on the stack
// object is what gets that right, because a spell on the stack has no
// effective characteristic and falls through to its printed type
// line, where the Kindred subtype lives.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b6d3dcf-aa5a-4516-bd48-a0723e86bfd1",
		Name:         "Door of Destinies",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseCreatureTypeAsEnters("Door of Destinies"),
		Static: []game.StaticAbility{
			effects.TribalScalingAnthem(
				effects.TribeFilter{Chosen: true, YoursOnly: true},
				func(source *game.Card, _ *game.Game) int {
					return source.Counters["charge"]
				},
			),
		},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventCast},
			AppliesTo: effects.YouCastASpellOfTheChosenType,
			Key:       "Door of Destinies — put a charge counter",
			Effect:    effects.Do(effects.CounterOnThis{Kind: game.CounterCharge, N: 1}),
		}},
	})
}
