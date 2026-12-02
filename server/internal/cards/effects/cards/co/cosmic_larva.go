package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cosmic Larva — Creature — Beast {1}{R}{R}, 7/6 (Fifth Dawn, #5604):
//
//	"Trample
//	 At the beginning of your upkeep, sacrifice this creature unless you
//	 sacrifice two lands."
//
// With fewer than two lands the Larva is sacrificed outright; otherwise its
// controller chooses between the two lands and the creature (Mold Demon's
// shape over lands). Both are real prompts, so the upkeep cannot pass
// unanswered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "97428d25-d850-4a98-8852-9440e06a9091",
		Name:            "Cosmic Larva",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Cosmic Larva — sacrifice it unless you sacrifice two lands", cosmicLarvaUpkeep),
		},
	})
}

func cosmicLarvaUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
		return nil
	}
	if len(effects.PermanentsControlledByMatching(g, item.Controller, effects.Land())) < 2 {
		return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
	}
	return effects.PickOption{
		Question: "Cosmic Larva — sacrifice two lands, or sacrifice Cosmic Larva",
		Options: []game.ChoiceOption{
			{Label: "Sacrifice two lands"},
			{Label: "Sacrifice Cosmic Larva"},
		},
		ThenKey: cosmicLarvaAnswer,
	}.Apply(ctx)
}

var cosmicLarvaAnswer = effects.OptionPickThen("option-pick/cosmic-larva-two-lands-or-this", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index != 0 {
		return effects.SacrificePermanent{Target: ctx.Source()}.Apply(ctx)
	}
	return effects.ChoosePermanents{
		Question: "Cosmic Larva — sacrifice two lands",
		Keyed:    cosmicLarvaLands,
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			return effects.PermanentsControlledByMatching(g, of, effects.Land()), 2, 2
		},
	}.Apply(ctx)
})

var cosmicLarvaLands = effects.RegisterPermanentsPick("prompt-run/cosmic-larva-two-lands", effects.PermanentsDef{Sacrifice: true})
