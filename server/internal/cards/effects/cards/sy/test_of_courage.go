package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Test of Courage — {G} Instant (Star Trek, #4973):
//
//	"Choose one —
//	 • Alter the Past — Exile target card from a graveyard. You gain 2
//	   life.
//	 • Obliterate the Transwarp Network — Destroy target artifact or
//	   enchantment with mana value 3 or less."
//
// The mode names are flavour words (CR 700.2h). Each mode has one target;
// a target that is illegal on resolution makes the spell do nothing (CR
// 608.2b), so a card that left the graveyard in response gains no life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "101b2387-58a1-4ef9-8395-0024713e217b",
		Name:         "Test of Courage",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerGraveyard},
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeDoing("Alter the Past — Exile target card from a graveyard. You gain 2 life.",
				effects.TargetCardInGraveyard("target card from a graveyard"),
				func(item *game.StackItem, ctx *effects.Context, occ int) error {
					t, ok := effects.ModeTarget(ctx, occ)
					if !ok {
						return nil
					}
					if err := (effects.ExileTarget{Target: t.ID}).Apply(ctx); err != nil {
						return err
					}
					return effects.GainLife{Player: item.Controller, Amount: 2}.Apply(ctx)
				}),
			effects.ModeDoing("Obliterate the Transwarp Network — Destroy target artifact or enchantment with mana value 3 or less.",
				effects.TargetPermanent("target artifact or enchantment with mana value 3 or less", effects.Or(effects.Artifact(), effects.Enchantment()), effects.ManaValueLE(3)),
				effects.DestroyTheModesTarget),
		),
	})
}
