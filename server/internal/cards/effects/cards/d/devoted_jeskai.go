package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Devoted Jeskai — Creature — Bird Monk {3}{U}, 3/4 (Unknown Event, S82 gap7
// f055, #6479):
//
//	"Flying
//	 When this creature enters, you may return target creature an opponent
//	 controls with mana value X or less to its owner's hand, where X is your
//	 devotion to Jeskai. (Each {U}, {R}, or {W} in the mana costs of
//	 permanents you control counts towards your devotion to Jeskai.)"
//
// X is read when the target is chosen (CR 601.2c, as the trigger goes on the
// stack) and again as it resolves (CR 608.2b): a creature whose mana value
// is now above X is an illegal target. The "you may" is asked as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3a34e9c5-8fa3-4d84-afa3-94a28ec15b2b",
		Name:            "Devoted Jeskai",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.WhenThisEnters("Devoted Jeskai — return target creature an opponent controls with mana value X or less to its owner's hand",
				effects.BounceTheTargetToHand),
				effects.TargetCreature("target creature an opponent controls with mana value X or less", effects.OpponentControls(), manaValueAtMostDevotion(effects.DevotionToJeskai))),
				"Devoted Jeskai — return a creature an opponent controls to its owner's hand?"),
		},
	})
}

// manaValueAtMostDevotion is "with mana value X or less, where X is your
// devotion to <clan>": the candidate's mana value against the chooser's
// devotion, read each time the clause is judged.
func manaValueAtMostDevotion(count func(*game.Game, uuid.UUID) int) effects.CardPredicate {
	return func(g *game.Game, you uuid.UUID, c game.Card) bool {
		return c.ManaValue() <= count(g, you)
	}
}
