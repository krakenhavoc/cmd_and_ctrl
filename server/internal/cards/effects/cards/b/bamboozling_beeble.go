package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bamboozling Beeble — Creature — Beeble {U}, 1/1 (Unfinity, S82 gap7
// batch f023):
//
//	"Protection from Robots
//	 {1}, {T}: The next time target player would roll one or more dice this
//	 turn, instead they roll that many dice plus one and you choose one of
//	 those rolls to ignore."
//
// Squid Fire Knight's shield (RollExtraDieNextTimeForEffect): one more die
// on that player's next roll this turn, and the Beeble's controller picks
// the roll to ignore once they are rolled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b8645fe4-884b-4511-b138-ea4ba2eee943",
		Name:            "Bamboozling Beeble",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from Robots"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}: The next time target player would roll one or more dice this turn, instead they roll that many dice plus one and you choose one of those rolls to ignore.",
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost()),
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetPlayer {
						g.RollExtraDieNextTimeForEffect(item.SourceCardID, item.Controller, t.ID, "Bamboozling Beeble")
						return nil
					}
				}
				return nil
			},
		}},
	})
}
