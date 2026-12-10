package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Werewhat — Creature — Werewolf {3}{G}, 4/3 (Mystery Booster 2 playtest
// card, S82 GAP12, #5465):
//
//	"Daybound
//	 As Werewhat enters the battlefield, you may exile a creature card from
//	 your graveyard or hand. If you do, that card becomes this creature's
//	 back face and that back face has nightbound. If you exiled a card from
//	 your hand this way, draw a card."
//
// Read under owner answer Q36 (docs/rulings/un-readings.md): the exiled
// card stays in exile the whole time; Werewhat's back face uses that card's
// face; when Werewhat leaves the battlefield the card stays in exile and
// Werewhat leaves alone.
//
// The "as enters" clause is a CR 614.1c replacement with the choice inside
// it (ADR 0098's EntryCardChoice, the graveyard-or-hand exile action): the
// prompt opens while the entry is paused, so the choice and its
// consequences come before Werewhat is on the battlefield (CR 614.12). The
// candidates are the creature cards in its controller's graveyard and hand;
// declining is always allowed. A card that really reached exile becomes the
// back face (ReplacementEvent.EntersWithBackFace, game/borrowed_face.go):
// Werewhat lands as a double-faced permanent whose back face is that card's
// face with nightbound added, reading that card's own catalog row and art.
// With daybound on the front and nightbound on the back, day and night turn
// it over (CR 702.145); entering at night it enters transformed (CR
// 702.145b). With no back face it can't transform (CR 701.27c, 712.9), and
// its daybound still makes it day (CR 702.145d).
//
// "If you exiled a card from your hand this way, draw a card" is read off
// the zone the named card was in as it was named
// (ReplacementEvent.EntryExiledFromHand), and drawn as part of the entry.
//
// No simplification.
const werewhatOracle = "660ac55e-023e-4153-bfc1-42995cb9cd77"

const werewhatQuestion = "As Werewhat enters, you may exile a creature card from your graveyard or hand. If you do, that card becomes its back face (with nightbound); if it came from your hand, draw a card."

func init() {
	effects.Register(effects.Spec{
		OracleID:        werewhatOracle,
		Name:            "Werewhat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDaybound},
		Replacements: []game.ReplacementEffect{
			effects.AsEntersChoosePermanents("Werewhat", werewhatQuestion, &game.EntryCardChoice{
				Action:   game.EntryCardExileFromGraveyardOrHand,
				Matches:  func(c game.Card) bool { return c.IsCreature() },
				Min:      0,
				Max:      1,
				Question: werewhatQuestion,
				Then:     werewhatBackFace,
			}),
		},
	})
}

// werewhatBackFace is the clause after "If you do": the card that really
// reached exile becomes the back face, with nightbound, and a card that came
// from the hand draws its controller a card.
func werewhatBackFace(g *game.Game, ev *game.ReplacementEvent, exiled []uuid.UUID) error {
	if len(exiled) != 1 {
		return nil
	}
	ev.EntersWithBackFace = &game.EntryBackFace{Card: exiled[0], Keywords: []string{game.KeywordNightbound}}
	if ev.EntryExiledFromHand > 0 && ev.Actor != uuid.Nil {
		return g.DrawNForEffect(ev.Actor, 1)
	}
	return nil
}
