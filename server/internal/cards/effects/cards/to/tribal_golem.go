package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const tribalGolemRegenGrant = "tribal-golem/regenerate"

// Tribal Golem — Artifact Creature — Golem {6}, 4/4 (Onslaught, #5610):
//
//	"This creature has trample as long as you control a Beast, haste as long
//	 as you control a Goblin, first strike as long as you control a Soldier,
//	 flying as long as you control a Wizard, and "{B}: Regenerate this
//	 creature" as long as you control a Zombie."
//
// Five conditional grants on itself, each its own layer-6 static: four
// keywords (Aerial Engineer's KeywordGrant) and Sedge Sliver's granted
// regeneration row, given while a Zombie is controlled. The Golem is not a
// Beast, Goblin, Soldier, Wizard or Zombie itself, so it never satisfies its
// own condition.
//
// No simplification.
func init() {
	self := func(sub string) func(*game.Card, *game.Game, *game.Card) bool {
		return effects.SelfWhileYouControlA(effects.Subtype(sub))
	}
	effects.Register(effects.Spec{
		OracleID:     "9027d519-2e89-404f-b357-22799aee1874",
		Name:         "Tribal Golem",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: tribalGolemRegenGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{B}: Regenerate this creature.",
				Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
				Cost:    effects.ManaCost("{B}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.Regenerate{Target: item.SourceCardID}.Apply(effects.NewContext(g, item))
				},
			}},
			Text: "{B}: Regenerate this creature.",
		}},
		Static: []game.StaticAbility{
			effects.KeywordGrant(self("Beast"), "trample"),
			effects.KeywordGrant(self("Goblin"), "haste"),
			effects.KeywordGrant(self("Soldier"), "first strike"),
			effects.KeywordGrant(self("Wizard"), "flying"),
			effects.GrantAbilities(self("Zombie"), tribalGolemRegenGrant),
		},
	})
}
