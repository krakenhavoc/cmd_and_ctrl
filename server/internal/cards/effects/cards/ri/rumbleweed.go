package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rumbleweed:
//
//	"This spell costs {1} less to cast for each land card in your graveyard.
//	 Reach, vigilance, trample
//	 When this creature enters, other creatures you control get +3/+3 and
//	 gain trample until end of turn."
//
// The discount is counted as the cost is determined (CR 601.2f) and
// reduces only the generic part; the mana value stays 11. The enters
// trigger affects the creatures you control as it resolves (CR 611.2c).
// Its two steps are declared (#9897, #9903), so the trigger-order check
// reads it as a team pump and a trample grant.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9cfc01a7-e291-4388-bd09-94846d72e291",
		Name:            "Rumbleweed",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "vigilance", "trample"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.Cmdr2S14LandCardsInYourGraveyard,
				"This spell costs {1} less to cast for each land card in your graveyard."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Rumbleweed — other creatures you control get +3/+3 and gain trample until end of turn",
				effects.Do(
					effects.PumpEachCreatureYouControl{Power: 3, Toughness: 3, Label: "Rumbleweed — +3/+3", Others: true},
					effects.CreaturesYouControlGainUntilEOT{Keywords: []string{"trample"}, Label: "Rumbleweed — trample until end of turn", Others: true},
				)),
		},
	})
}
