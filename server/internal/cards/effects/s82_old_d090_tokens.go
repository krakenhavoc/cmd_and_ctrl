package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d090_tokens.go — the Festering Goblin Skirk Ridge Exhumer makes
// (Future Sight, S82 gap batch d090, #5594). A catalog template; the slug is an
// on-disk identity: never renamed, never reused.

// OldD090FesteringGoblinToken is "a 1/1 black Zombie Goblin creature token
// named Festering Goblin. It has 'When this token dies, target creature gets
// -1/-1 until end of turn.'"
func OldD090FesteringGoblinToken() game.Card {
	return TokenFromCatalog(printedOldD090FesteringGoblinToken)
}

func printedOldD090FesteringGoblinToken() TokenTemplate {
	return TokenTemplate{
		Slug: "festering-goblin",
		Card: game.Card{
			Name:      "Festering Goblin",
			TypeLine:  "Token Creature — Zombie Goblin",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"B"},
		},
		Triggered: []game.TriggeredAbility{
			Targeting(WhenThisDies("Festering Goblin — target creature gets -1/-1 until end of turn", BoostTargetUntilEOT("Festering Goblin — -1/-1", -1, -1)),
				TargetCreature("target creature")),
		},
		Text: "When this token dies, target creature gets -1/-1 until end of turn.",
	}
}
