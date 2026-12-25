package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// sac_payment.go — #7925. An opponent's item that targets a permanent
// of the seat's matches `sac_outlet` (#3555's Q1, targetSavingKinds):
// giving up the target leaves the item without it. The
// enumerator offers one move per payment, so only a move whose payment
// gives up one of the targeted permanents does that. Woe Strider's
// "Sacrifice another creature: Scry 1." can never give up Woe Strider,
// so removal aimed at Woe Strider alone no longer holds it.
//
// The narrowing applies only where `sac_outlet` matches through those
// targets alone (sacOnlyTargets): a sweep, an edict, a target on the
// seat itself or a combat still makes every payment an answer, as does
// any other kind the move matches.

// sacPaymentNarrow drops `sac_outlet` from matched for a move whose
// payment (gaveUp: the permanents it sacrifices, exiles or returns)
// gives up none of the targeted permanents. A move that gives up
// nothing is left as it is.
func (w *answerWindow) sacPaymentNarrow(matched game.Answers, gaveUp ...[]uuid.UUID) game.Answers {
	if !w.sacOnlyTargets || !matched.Has(game.AnswerSacOutlet) {
		return matched
	}
	paid := false
	for _, ids := range gaveUp {
		for _, id := range ids {
			paid = true
			if w.sacTargets[id] {
				return matched
			}
		}
	}
	if !paid {
		return matched
	}
	return matched &^ game.AnswerSacOutlet
}

// selfPayment is the source's own ID when its cost sacrifices it, for
// sacPaymentNarrow: a row that gives up its targeted source answers.
func selfPayment(source *game.Card, sacrificesSelf bool) []uuid.UUID {
	if source == nil || !sacrificesSelf {
		return nil
	}
	return []uuid.UUID{source.InstanceID}
}
