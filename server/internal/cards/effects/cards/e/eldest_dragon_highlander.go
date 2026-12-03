package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eldest Dragon Highlander — Legendary Creature — Elder Dragon
// {W}{W}{U}{U}{B}{B}{R}{R}{G}{G}, 7/7 (Unknown Event, S82 gap7 f056, #6479):
//
//	"Flying, trample, rampage 2
//	 {W}{U}{B}{R}{G}: Elder Dragons you control get +7/+7 until end of turn.
//	 At the beginning of your upkeep, sacrifice Eldest Dragon Highlander
//	 unless you pay {W}{U}{B}{R}{G}."
//
// Chromium's shape: the keywords are the engine's and the upkeep tax is the
// Legends Elder Dragons' shared UpkeepSacrificeUnlessYouPay. The pump reaches
// the Elder Dragons its controller controls as it resolves (CR 611.2c), the
// Highlander included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1c2e5bbf-9b09-46c6-b654-fb7c887f3f8b",
		Name:            "Eldest Dragon Highlander",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample", "rampage 2"},
		Triggered: []game.TriggeredAbility{
			effects.UpkeepSacrificeUnlessYouPay("Eldest Dragon Highlander", "{W}{U}{B}{R}{G}"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}{U}{B}{R}{G}: Elder Dragons you control get +7/+7 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 7, Toughness: 7}},
			Cost:    effects.ManaCost("{W}{U}{B}{R}{G}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.BoostUntilEOT{
					Match:     effects.And(effects.Creature(), effects.YouControl(), effects.HasSubtype("Elder"), effects.HasSubtype("Dragon")),
					Power:     7,
					Toughness: 7,
					Label:     "Eldest Dragon Highlander — Elder Dragons get +7/+7",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
