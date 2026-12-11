package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Plaxmanta — Creature — Beast {1}{U}, 2/2 (Dissension, #5598):
//
//	"Flash
//	 When this creature enters, creatures you control gain shroud until end
//	 of turn. (They can't be the targets of spells or abilities.)
//	 When this creature enters, sacrifice it unless {G} was spent to cast it."
//
// The shroud is Blinding Fog's grant to the creatures you control as the
// trigger resolves (CR 611.2c).
// The sacrifice is disSacrificeUnlessSpent: it reads what paid for the
// spell this permanent was (CR 400.7d), so a creature put onto the
// battlefield without being cast is sacrificed too. The auto-tapper is
// asked to spend the colour (WantsColors), an ordering and never a filter.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "36780340-824d-420b-b41b-182f88d944de",
		Name:            "Plaxmanta",
		Purpose:         game.Purpose{Answers: game.AnswerProtect | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		ReadsManaSpent:  game.ReadsOwnPayment,
		WantsColors:     []string{"G"},
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Plaxmanta — creatures you control gain shroud until end of turn", effects.Do(effects.GrantKeywordUntilEOT{
				Match:    effects.And(effects.Creature(), effects.YouControl()),
				Keywords: []string{"shroud"},
				Label:    "Plaxmanta — shroud",
			})),
			effects.DisSacrificeUnlessSpent("Plaxmanta", "G"),
		},
	})
}
