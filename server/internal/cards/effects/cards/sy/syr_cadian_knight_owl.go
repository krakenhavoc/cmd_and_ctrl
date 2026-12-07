package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Syr Cadian, Knight Owl — {3}{W}{W} Legendary Creature — Bird Knight 4/4
// (Unknown Event, GAP7 batch f245, #6479):
//
//	"Knightlifelink (Damage dealt by Knights you control also causes you to
//	 gain that much life.)
//	 {W}: Syr Cadian gains vigilance until end of turn. Activate only from
//	 sunrise to sunset.
//	 {B}: Syr Cadian gains flying until end of turn. Activate only from
//	 sunset to sunrise."
//
// Knightlifelink is the reminder text: lifelink (CR 702.15a), for the Knights
// its controller controls (Syr Cadian is one), so it is a layer-6 lifelink
// grant to them. Sunrise to sunset is the day designation and sunset to
// sunrise the night one (CR 731); with neither designation neither ability
// can be activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d847854a-8449-4731-a320-b144995042f4",
		Name:         "Syr Cadian, Knight Owl",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			func() game.StaticAbility {
				ab := effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Knight"}, YoursOnly: true}, "lifelink")
				ab.Label = "Knightlifelink — Knights you control have lifelink."
				return ab
			}(),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:     "{W}: Syr Cadian gains vigilance until end of turn. Activate only from sunrise to sunset.",
				Purpose:   game.Purpose{Answers: game.AnswerPump},
				Cost:      effects.ManaCost("{W}"),
				Condition: func(g *game.Game, _, _ uuid.UUID) bool { return g.IsDay() },
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"vigilance"},
						Label: "Syr Cadian gains vigilance"}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:     "{B}: Syr Cadian gains flying until end of turn. Activate only from sunset to sunrise.",
				Purpose:   game.Purpose{Answers: game.AnswerPump},
				Cost:      effects.ManaCost("{B}"),
				Condition: func(g *game.Game, _, _ uuid.UUID) bool { return g.IsNight() },
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"flying"},
						Label: "Syr Cadian gains flying"}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
