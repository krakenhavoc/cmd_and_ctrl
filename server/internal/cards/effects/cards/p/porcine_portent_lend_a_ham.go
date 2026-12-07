package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Porcine Portent // Lend a Ham — an Adventure card (CR 715, Alchemy: Wilds
// of Eldraine, Arena; S82 GAP8 g042, S8-26, #6479):
//
//	Porcine Portent — Enchantment {3}{W}
//	  "When Porcine Portent enters, conjure a card of your choice from the
//	   Three Pigs spellbook onto the battlefield.
//	   Boars you control get +1/+1."
//	Lend a Ham — Instant — Adventure {2}{B}
//	  "Exile target creature. You gain 1 life for each Boar you control."
//
// The enters trigger offers the whole Three Pigs spellbook (spellbooks.go,
// ConjureFromSpellbookOfYourChoice) and conjures the pick onto the
// battlefield, where the anthem (a tribal lord limited to your own Boars,
// changelings included) already sees it. The Adventure half is under the
// "#1" key; its life is counted as it resolves, after the exile (CR 608.2c),
// so a Boar of yours it exiled is not counted.
//
// No simplification.
func init() {
	const oracle = "1e85ed89-da61-4ab2-8616-eb2456724268"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Porcine Portent",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Boar"}, YoursOnly: true}, 1, 1),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Porcine Portent — conjure a card of your choice from the Three Pigs spellbook onto the battlefield",
				effects.Do(effects.ConjureFromSpellbookOfYourChoice{Book: effects.CheckSpellbook("Three Pigs"), Zone: game.ZoneBattlefield})),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Lend a Ham",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if err := (effects.ExileChosenTarget{}).Apply(ctx); err != nil {
				return err
			}
			return effects.GainLife{Amount: effects.CountYouControl(ctx, effects.OfSubtype("Boar"))}.Apply(ctx)
		},
	})
}
