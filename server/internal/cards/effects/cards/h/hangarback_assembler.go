package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hangarback Assembler — Artifact {1}{W} (Year of Aetherdrift, Arena Alchemy;
// #6479):
//
//	"Start your engines!
//	 When this artifact enters, conjure a card named Hangarback Walker onto the
//	 battlefield, then put a +1/+1 counter on it.
//	 Max speed — At the beginning of your end step, put a +1/+1 counter on each
//	 artifact creature and/or Vehicle you control."
//
// The Walker enters with X = 0 counters, so the counter is the conjure's tail,
// told the card that landed, and runs before state-based actions are checked
// (CR 704.3): the Walker never sees an empty moment. Max speed is the shared
// max-speed trigger on an end step.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c18d9839-d04e-4ffc-b3d0-02745a3ef6b8",
		Name:            "Hangarback Assembler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{effects.StartYourEngines},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Hangarback Assembler — conjure a card named Hangarback Walker onto the battlefield, then put a +1/+1 counter on it",
				effects.Do(effects.CheckConjure("Hangarback Assembler", effects.Conjure{Names: []string{"Hangarback Walker"}, Zone: game.ZoneBattlefield, ThenTail: hangarbackAssemblerCounter}))),
			effects.MaxSpeedTrigger(effects.AtYourEndStep("Hangarback Assembler — put a +1/+1 counter on each artifact creature and/or Vehicle you control",
				effects.B30PutCounterOnEachArtifactCreatureOrVehicleYouControl)),
		},
	})
}

// hangarbackAssemblerCounter puts the +1/+1 counter on the conjured Walker. An
// on-disk key: never renamed, never reused.
var hangarbackAssemblerCounter = effects.CardTail("conjure/hangarback-assembler-counter", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
