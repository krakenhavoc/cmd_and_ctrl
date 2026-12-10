package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chief Engineer (Rank) — Rank (Black Lotus Unknown Planechase, GAP7 batch
// f236, seam S7-21, #6479):
//
//	"Watchful Eye — At the beginning of combat on your turn, target creature
//	 you control gains vigilance until end of turn.
//	 Miracle Worker — {5}: Reveal cards from the top of your library until
//	 you reveal a nonland card. You may cast that card without paying its
//	 mana cost. Activate only once."
//
// A Rank card in its owner's command zone (game/rank.go). Watchful Eye
// triggers from there. Miracle Worker is activated from the command zone,
// once per game: the revealed cards stay in the library (nothing moves
// them), and the nonland card may be cast from it as the ability resolves
// (CR 608.2g). Scryfall lists the keyword Miracle for the ability's name;
// the card has no miracle ability.
//
// No simplification.
func init() {
	const name = "Chief Engineer (Rank)"
	const watchful = name + " — Watchful Eye: target creature you control gains vigilance until end of turn"
	trigger := effects.Targeting(effects.On(game.EventStepBegan, effects.StepBegan(game.StepBeginCombat, true), watchful,
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"vigilance"}, Label: watchful}.Apply(ctx)
		}), effects.TargetCreature("target creature you control", effects.YouControl()))
	effects.Register(effects.Spec{
		OracleID:     "53247633-94ec-4033-ac3f-a87d154f51b8",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{trigger},
		Activated: []effects.ActivatedAbility{{
			Label:    "Miracle Worker — {5}: Reveal cards from the top of your library until you reveal a nonland card. You may cast that card without paying its mana cost. Activate only once.",
			Zones:    effects.RankZone,
			Purpose:  game.Purpose{Answers: game.AnswerValue},
			Cost:     effects.ManaCost("{5}"),
			OnlyOnce: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.RevealUntilNonlandMayCastFree(effects.NewContext(g, item), item.Controller, name+" — Miracle Worker")
			},
		}},
	})
}
