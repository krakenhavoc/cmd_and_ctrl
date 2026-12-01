package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Preeminent Captain — Creature — Kithkin Soldier {2}{W}, 2/2 (Magic 2015, S82
// gap batch c014, #5556):
//
//	"First strike
//	 Whenever this creature attacks, you may put a Soldier creature card from
//	 your hand onto the battlefield tapped and attacking."
//
// Kinscaer Sentry's put (hand_attacker_put.go): the Soldier enters tapped and
// attacking a player, planeswalker or battle its controller chooses (CR 508.4),
// never declared as an attacker so it triggers nothing that watches attacks.
// The candidates are the Soldier creature cards in the hand as the trigger
// resolves; nothing follows the entry.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b6801429-3995-4571-92f9-ef211675c5d5",
		Name:            "Preeminent Captain",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Preeminent Captain — you may put a Soldier creature card from your hand onto the battlefield tapped and attacking",
				func(g *game.Game, item *game.StackItem) error {
					preeminentCaptainPutter.Offer(g, item, effects.HandCardsMatching(g, item.Controller, effects.And(effects.Creature(), effects.Subtype("Soldier"))),
						"Preeminent Captain — you may put a Soldier creature card from your hand onto the battlefield tapped and attacking")
					return nil
				}),
		},
	})
}

// preeminentCaptainPutter is the put: keys "choose-cards/preeminent-captain-put"
// and "option-pick/preeminent-captain-attacks".
var preeminentCaptainPutter = effects.NewHandAttackerPutter("preeminent-captain", "Preeminent Captain", preeminentCaptainEntered)

// preeminentCaptainEntered follows the entry with nothing: no "if you do" is
// printed. An on-disk key.
var preeminentCaptainEntered = effects.EnteredTail("preeminent-captain/entered", func(_ *effects.Context, _ uuid.UUID, _ game.TailOutcome) error {
	return nil
})
