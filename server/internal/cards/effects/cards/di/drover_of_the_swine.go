package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Drover of the Swine — Creature — Human Warlock {2}{W}{B}{G}, 5/5
// (Alchemy: Wilds of Eldraine, Arena; S82 GAP8 g042, S8-26, #6479):
//
//	"When Drover of the Swine enters, choose one —
//	 • Conjure a card of your choice from the Three Pigs spellbook onto the
//	   battlefield.
//	 • Return up to three target Boar creature cards with different names
//	   from your graveyard to the battlefield."
//
// A modal enters trigger (Brotherhood Outcast's shape). The first bullet
// offers the whole Three Pigs spellbook (spellbooks.go,
// ConjureFromSpellbookOfYourChoice) and conjures the pick onto the
// battlefield. The second is Behold the Sinister Six!'s set rule
// (EachDifferentName) on a mode's targets, capped at three; the picks still
// legal as it resolves (CR 608.2b) return together (CR 603.6a).
//
// No simplification.
func init() {
	returns := effects.TargetCardInGraveyard("up to three target Boar creature cards with different names from your graveyard",
		effects.Creature(), effects.OfSubtype("Boar"), effects.YouOwn()).WithCount(0, 3).EachDifferent(effects.EachDifferentName())

	enters := effects.WhenThisEnters("Drover of the Swine — choose one", func(*game.Game, *game.StackItem) error { return nil })
	enters.Modes = effects.ChooseOne(
		effects.ModeDoing("Conjure a card of your choice from the Three Pigs spellbook onto the battlefield.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.ConjureFromSpellbookOfYourChoice{Book: effects.CheckSpellbook("Three Pigs"), Zone: game.ZoneBattlefield}.Apply(ctx)
			}),
		effects.ModeWithPurpose(effects.ModeDoing("Return up to three target Boar creature cards with different names from your graveyard to the battlefield.", returns,
			func(_ *game.StackItem, ctx *effects.Context, occ int) error {
				var ids []uuid.UUID
				for _, t := range ctx.ModeTargets(occ) {
					if t.Kind == game.TargetCard && ctx.IsTargetLegal(t) {
						ids = append(ids, t.ID)
					}
				}
				if len(ids) == 0 {
					return nil
				}
				return effects.ReturnFromGraveyardTogether{Targets: ids}.Apply(ctx)
			}),
			effects.ForTargets(effects.Reanimates(0))),
	)
	effects.Register(effects.Spec{
		OracleID:     "b46b282a-5cb1-4ef2-8a07-6af922cf09c2",
		Name:         "Drover of the Swine",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{enters},
	})
}
