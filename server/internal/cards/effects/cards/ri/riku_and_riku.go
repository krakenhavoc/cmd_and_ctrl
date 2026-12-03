package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Riku and Riku — Legendary Creature — Human Wizard {2}{R/G}{U}, 2/2 (Unknown
// Event, S82 gap7 f068, #6479):
//
//	"Double strike
//	 {U}{R}: Copy target instant or sorcery spell you control. Activate this
//	 ability only once.
//	 {G}{U}: Copy target creature spell you control. Activate this ability only
//	 once. (Copies of permanent spells enter the battlefield as tokens.)"
//
// Two activated abilities, each with the OnlyOnce bit (CR 602.5b: once for the
// object, so a Riku that leaves and returns may use each again). A copy is made
// by its activator (CR 707.10) and the copy of an instant or sorcery may take
// new targets (CR 707.10c).
//
// No simplification.
func init() {
	copyTarget := func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			return effects.CopySpell{StackID: t.ID, Controller: ctx.Controller(), ChooseNewTargets: true}.Apply(ctx)
		}
		return nil
	}
	effects.Register(effects.Spec{
		OracleID:        "d5f626b2-162f-4388-8f0c-93aa33ce390c",
		Name:            "Riku and Riku",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Activated: []effects.ActivatedAbility{
			{
				Label:    "{U}{R}: Copy target instant or sorcery spell you control. Activate this ability only once.",
				Cost:     effects.ManaCost("{U}{R}"),
				Targets:  effects.TargetInstantOrSorcerySpell("target instant or sorcery spell you control", effects.YouControl()),
				OnlyOnce: true,
				Effect:   copyTarget,
			},
			{
				Label:    "{G}{U}: Copy target creature spell you control. Activate this ability only once.",
				Cost:     effects.ManaCost("{G}{U}"),
				Targets:  effects.TargetSpell("target creature spell you control", effects.Creature(), effects.YouControl()),
				OnlyOnce: true,
				Effect:   copyTarget,
			},
		},
	})
}
