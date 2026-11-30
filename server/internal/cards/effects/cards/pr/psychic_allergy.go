package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Psychic Allergy — Enchantment {3}{U}{U} (The Dark, S82 OLD b857, #5638):
//
//	"As this enchantment enters, choose a color.
//	 At the beginning of each opponent's upkeep, this enchantment deals X damage to that player, where
//	 X is the number of nontoken permanents of the chosen color they control.
//	 At the beginning of your upkeep, destroy this enchantment unless you sacrifice two Islands."
//
// The colour is chosen as it enters (CR 614.12) and stored on the permanent; X is counted as the
// trigger resolves, through the layered view (CR 608.2h). The upkeep tax is Hecatomb's shape: a
// controller with fewer than two Islands destroys it at once, otherwise they pick which to do.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "58e0cc31-7f7c-4cea-9453-d377a039da36",
		Name:         "Psychic Allergy",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseColorAsEnters(game.ColorForHarm, "Psychic Allergy"),
		Triggered: []game.TriggeredAbility{
			effects.AtEachOpponentsUpkeep("Psychic Allergy — X damage to that player, X the nontoken permanents of the chosen color they control",
				psychicAllergyDamage),
			effects.AtYourUpkeep("Psychic Allergy — destroy it unless you sacrifice two Islands", psychicAllergyTax),
		},
	})
}

func psychicAllergyDamage(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	player := ctx.Trigger().Event.Actor
	color := g.ChosenColorOf(item.SourceCardID)
	if player == uuid.Nil || color == "" {
		return nil
	}
	n := len(effects.PermanentsControlledByMatching(g, player, func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return !c.IsToken() && c.HasColorWord(color)
	}))
	return effects.DealDamage{Source: item.SourceCardID, Target: player, Amount: n}.Apply(ctx)
}

func psychicAllergyIslands(g *game.Game, of uuid.UUID) []uuid.UUID {
	return effects.PermanentsControlledByMatching(g, of, effects.Subtype("Island"))
}

func psychicAllergyTax(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if len(psychicAllergyIslands(g, item.Controller)) < 2 {
		return effects.DestroyTarget{Target: item.SourceCardID}.Apply(ctx)
	}
	return effects.PickOption{
		Question: "Psychic Allergy — sacrifice two Islands, or destroy Psychic Allergy",
		Options: []game.ChoiceOption{
			{Label: "Sacrifice two Islands"},
			{Label: "Destroy Psychic Allergy"},
		},
		ThenKey: psychicAllergyAnswer,
	}.Apply(ctx)
}

var psychicAllergyAnswer = effects.OptionPickThen("option-pick/s82-old-b857-psychic-allergy-two-islands-or-this", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index != 0 {
		return effects.DestroyTarget{Target: ctx.Source()}.Apply(ctx)
	}
	return effects.ChoosePermanents{
		Question: "Psychic Allergy — sacrifice two Islands",
		Keyed:    psychicAllergyIslandsPick,
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			return psychicAllergyIslands(g, of), 2, 2
		},
	}.Apply(ctx)
})

var psychicAllergyIslandsPick = effects.RegisterPermanentsPick("prompt-run/s82-old-b857-psychic-allergy-two-islands", effects.PermanentsDef{Sacrifice: true})
