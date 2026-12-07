package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Interrogation Robot — Artifact Creature — Construct {3}, 2/2 (unk):
//
//	"{T}, Discard a card: Choose a card name that hasn't been chosen among
//	 Who, What, When, Where, and Why. Create a copy of the card with the
//	 chosen name. You may cast the copy. (You still pay its costs.
//	 Who//What//When//Where//Why is a split card from Unhinged.)"
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): "hasn't been chosen" is scoped to this object for this game,
// so each name chosen is noted on the Robot (game.Card.Notes, CR 400.7: a
// Robot that leaves and returns is a new object with nothing noted). The
// copy is the named half of the five-way split card, cast as that half:
// a copy of the catalog card (S8-03, CR 707.13) offered for a cast while
// the ability resolves (CR 707.12) at its own cost, opening only that face
// (CardCopyOffer.Faces). With all five names chosen, nothing happens.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9cf93bd7-b1b4-4044-aa48-595e9537ee5d",
		Name:            "Interrogation Robot",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"Each Robot remembers the names it has chosen for as long as it stays on the battlefield, and the copy is cast as the half you named."},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Discard a card: Choose a card name that hasn't been chosen among Who, What, When, Where, and Why. Create a copy of the card with the chosen name. You may cast the copy.",
			Cost:    effects.Plus(effects.TapCost(), effects.DiscardACard()),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				var options []game.ChoiceOption
				var words []string
				var faces []int
				noted := g.NotesForEffect(item.SourceCardID)
				for i, name := range interrogationRobotNames {
					if game.NotedIn(noted, name) {
						continue
					}
					options = append(options, game.ChoiceOption{Label: name})
					words = append(words, name)
					faces = append(faces, i)
				}
				if len(options) == 0 {
					return nil
				}
				g.QueueOptionPickForEffect(game.OptionPickPrompt{
					Chooser:  item.Controller,
					Source:   item.SourceCardID,
					Question: "Interrogation Robot — choose a card name that hasn't been chosen",
					Options:  options,
					ThenKey:  interrogationRobotChose,
					Carry:    []uuid.UUID{item.SourceCardID, item.Controller},
					Words:    words,
					Nums:     faces,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			},
		}},
	})
}

// interrogationRobotNames are the five halves of Who // What // When //
// Where // Why, in face order.
var interrogationRobotNames = []string{"Who", "What", "When", "Where", "Why"}

// whoWhatWhenWhereWhyOracle is the split card's oracle ID.
const whoWhatWhenWhereWhyOracle = "adfe1b07-dd82-4c39-a7a6-ded0b1c39761"

// interrogationRobotChose notes the chosen name on the Robot and offers a
// copy of the split card, castable as that half. An on-disk key: never
// renamed, never reused.
var interrogationRobotChose = game.RegisterOptionPickThen("option-pick/interrogation-robot-name", func(g *game.Game, r game.OptionPicked) error {
	if len(r.Carry) < 2 || r.Index < 0 || r.Index >= len(r.Words) || r.Index >= len(r.Nums) {
		return nil
	}
	robot, player := r.Carry[0], r.Carry[1]
	g.AddNoteForEffect(robot, r.Words[r.Index])
	t, ok := game.CatalogTemplateForEffect(whoWhatWhenWhereWhyOracle)
	if !ok {
		return nil
	}
	g.CopyCatalogCardsAndOfferCastForEffect(game.CardCopyOffer{
		Player:           player,
		Source:           robot,
		SourceName:       "Interrogation Robot",
		Timing:           game.TimingFlash,
		DuringResolution: true,
		Faces:            []int{r.Nums[r.Index]},
	}, []game.Card{t})
	return nil
})
