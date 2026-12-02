package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d091_tokens.go — the Spark Elemental Sparkspitter makes (Future
// Sight, S82 gap batch d091, #5594). A catalog template; the slug is an on-disk
// identity: never renamed, never reused.

// OldD091SparkElementalToken is "a 3/1 red Elemental creature token named Spark
// Elemental. It has trample, haste, and 'At the beginning of the end step,
// sacrifice this token.'"
func OldD091SparkElementalToken() game.Card {
	return TokenFromCatalog(printedOldD091SparkElementalToken)
}

func printedOldD091SparkElementalToken() TokenTemplate {
	return TokenTemplate{
		Slug: "spark-elemental",
		Card: game.Card{
			Name:      "Spark Elemental",
			TypeLine:  "Token Creature — Elemental",
			Power:     3,
			Toughness: 1,
			Colors:    []string{"R"},
			Keywords:  []string{"trample", "haste"},
		},
		Triggered: []game.TriggeredAbility{
			AtEachStep(game.StepEnd, "Spark Elemental — sacrifice this token", SacrificeThisIfStillOnBattlefield),
		},
		Text: "Trample, haste\nAt the beginning of the end step, sacrifice this token.",
	}
}
