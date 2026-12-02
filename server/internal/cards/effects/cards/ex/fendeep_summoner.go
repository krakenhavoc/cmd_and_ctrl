package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fendeep Summoner — Creature — Treefolk Shaman {4}{B}, 3/5 (Morningtide, #5592):
//
//	"{T}: Up to two target Swamps each become 3/5 Treefolk Warrior creatures in
//	 addition to their other types until end of turn."
//
// Mishra's Factory's animation (layer 4 types and subtypes, layer 7b base
// power and toughness, until end of turn) over each of up to two target Swamps
// still legal as it resolves (CR 608.2b); the land keeps its types.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7f207f0d-0834-45fc-aec3-534ec73cdc58",
		Name:         "Fendeep Summoner",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Up to two target Swamps each become 3/5 Treefolk Warrior creatures in addition to their other types until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Cost:    effects.TapCost(),
			Targets: effects.OldD057UpToTwoSwamps(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					if err := (effects.ScopedEffectFor{
						Target: t.ID,
						Mods: append([]game.Mod{
							game.AddTypesMod("Creature"),
							game.AddSubtypesMod(ctx.TextSubtypes("Treefolk", "Warrior")...),
						}, game.SetBasePTMods(3, 5)...),
						Duration: effects.DurationUntilEndOfTurn(ctx),
						Label:    "Fendeep Summoner — a 3/5 Treefolk Warrior creature until end of turn",
					}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			},
		}},
	})
}
