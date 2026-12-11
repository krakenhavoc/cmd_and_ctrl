package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Night Nurse, Healer of Heroes — {1}{W} Legendary Creature — Human Doctor
// Hero 2/1 (Marvel Super Heroes, #4455):
//
//	"Flash
//	 Lifelink
//	 When Night Nurse enters, choose target permanent card in your graveyard
//	 that was put there from anywhere this turn. Return it to your hand."
//
// The target is a permanent card in your graveyard with a graveyard arrival
// in this turn's events (the same scan descend uses), so a card that sat
// there since an earlier turn is not offered, and a card that went away and
// came back is. The clause is re-judged on resolution (CR 608.2b), and the
// shared return-to-hand step does the move.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e3559565-0512-4525-addb-bf27903bcd13",
		Name:            "Night Nurse, Healer of Heroes",
		Purpose:         game.Purpose{Answers: game.AnswerSurvive | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Night Nurse — return target permanent card put into your graveyard this turn to your hand", effects.ReturnTargetCardToHand),
				effects.TargetCardInGraveyard("target permanent card in your graveyard that was put there from anywhere this turn",
					effects.YouOwn(), mshB6PutIntoGraveyardThisTurn)),
		},
	})
}

// mshB6PutIntoGraveyardThisTurn passes a permanent card with a graveyard
// arrival from any other zone in this turn's events.
func mshB6PutIntoGraveyardThisTurn(g *game.Game, _ uuid.UUID, c game.Card) bool {
	if !effects.IsPermanentCard(c) {
		return false
	}
	for _, ev := range g.EventsThisTurn() {
		if ev.CardID == c.InstanceID && ev.NewZone == game.ZoneGraveyard && ev.OldZone != game.ZoneGraveyard {
			return true
		}
	}
	return false
}
