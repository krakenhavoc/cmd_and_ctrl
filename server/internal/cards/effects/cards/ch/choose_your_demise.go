package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Choose Your Demise — Scheme (Duskmourn Commander, GAP7 batch f214, seam
// S7-19, ADR 0231):
//
//	"When you set this scheme in motion, look at the top four cards of
//	 your library and separate them into a face-down pile and a face-up
//	 pile. An opponent chooses one of those piles. Put the cards in that
//	 pile into your hand and the rest on the bottom of your library in any
//	 order."
//
// Riddles in the Dark's split (face_down_piles.go): the archenemy looks
// and separates, an opponent the archenemy names picks a pile seeing only
// the face-up cards and the face-down pile's size. The pile picked goes to
// the archenemy's hand; the other goes to the bottom of their library in
// the order they choose, not to the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af7aa378-efab-47ed-91ed-c10ea9798d18",
		Name:         "Choose Your Demise",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Choose Your Demise — look at the top four cards and separate them into a face-down pile and a face-up pile; an opponent chooses one",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					me := ctx.Controller()
					looked := g.LookAtTopOfPlayersLibraryForEffect(me, me, 4)
					return effects.ChoosePlayer{
						Among:    effects.Opponents,
						Question: "Choose Your Demise — choose an opponent to choose one of the piles",
						Decides:  true,
						ThenKey:  chooseYourDemiseChooser,
						Carry:    looked,
					}.Apply(ctx)
				}),
		},
	})
}

// chooseYourDemiseChooser is the split, once the opponent who picks is
// named. The carry is the cards looked at. An on-disk key: never renamed, never reused.
var chooseYourDemiseChooser = effects.ChoosePlayerThen("option-pick/choose-your-demise-chooser",
	func(ctx *effects.Context, chooser uuid.UUID, carry []uuid.UUID) error {
		if chooser == uuid.Nil {
			return nil
		}
		looked := carry
		return effects.PileSplit{
			Splitter:      ctx.Controller(),
			Chooser:       chooser,
			Owner:         ctx.Controller(),
			SplitQuestion: "Choose Your Demise — choose the cards for the face-down pile; the rest go face up",
			PickQuestion:  "Choose Your Demise — choose a pile; it goes into their hand and the rest on the bottom of their library",
			Cards:         looked,
			FaceDown:      true,
			ThenTail:      ctx.Tail(chooseYourDemiseSettle),
		}.Apply(ctx)
	})

// chooseYourDemiseSettle puts the pile picked into the controller's hand
// and the other on the bottom of their library in the order they choose.
// An on-disk key: never renamed, never reused.
var chooseYourDemiseSettle = effects.PileTail("then/choose-your-demise-hand-and-bottom", func(ctx *effects.Context, taken, left []uuid.UUID, _ game.TailOutcome) error {
	g := ctx.Game
	me := ctx.Controller()
	g.TakeFromLibraryToHandForEffect(me, taken)
	var rest []uuid.UUID
	for _, id := range left {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneLibrary {
			rest = append(rest, id)
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return effects.PutInLibraryInAnyOrder{
		Chooser:   me,
		Cards:     rest,
		From:      game.ZoneLibrary,
		Placement: game.LibraryPlaceBottom,
		Label:     "Choose Your Demise — put the rest on the bottom of your library in any order",
	}.Apply(ctx)
})
