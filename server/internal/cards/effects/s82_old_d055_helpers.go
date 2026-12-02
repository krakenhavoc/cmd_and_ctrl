package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d055_helpers.go — the Onslaught "Words of ..." enchantments (#5610).

// OldD055WordsAbility is the one activated ability the Words of ... cards
// share: "{1}: The next time you would draw a card this turn, <text>
// instead." It writes the one-shot draw replacement (ModNextDrawInstead,
// Aladdin's Lamp's seam) naming the card's registered body, for its own
// controller, who is the player the ability says "you" of.
func OldD055WordsAbility(text, bodyKey string) ActivatedAbility {
	label := "The next time you would draw a card this turn, " + text + " instead."
	return ActivatedAbility{
		Label:   "{1}: " + label,
		Purpose: game.Purpose{Answers: game.AnswerValue},
		Cost:    ManaCost("{1}"),
		Effect: func(g *game.Game, item *game.StackItem) error {
			g.NextDrawInsteadForEffect(item.SourceCardID, item.Controller, item.Controller, bodyKey, 0, label)
			return nil
		},
	}
}

// OldD055OwnPermanentCandidates is the offer of "a permanent they control":
// every permanent `of` controls, one to be picked.
func OldD055OwnPermanentCandidates(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	out := PermanentsControlledByMatching(g, of, nil)
	return out, 1, 1
}

// OldD055FinishParkedDraw is the continuation of a replaced draw whose body
// asked a question: the draw's handle is the last list of the carry.
func OldD055FinishParkedDraw(g *game.Game, carry []uuid.UUID) error {
	lists := UnpackIDLists(carry)
	if len(lists) == 0 || len(lists[len(lists)-1]) == 0 {
		return nil
	}
	return game.DrawDoneByID(lists[len(lists)-1][0]).Run(g)
}
