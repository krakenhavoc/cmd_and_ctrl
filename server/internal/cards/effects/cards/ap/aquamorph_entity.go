package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The two forms of an Aquamorph Entity, as the anchor words its "as this creature
// enters or is turned face up" prompt offers (ADR 0071): the printed text.
const (
	aquamorphEntityTall = "5/1"
	aquamorphEntityWide = "1/5"
)

// Aquamorph Entity — Creature — Shapeshifter {2}{U}{U}, */* (Duel Decks: Ajani vs.
// Nicol Bolas, S82 gap batch c014, #5555):
//
//	"As this creature enters or is turned face up, it becomes your choice of 5/1
//	 or 1/5.
//	 Morph {2}{U}"
//
// Primal Clay's as-enters choice (EntryForms: the size is written onto the
// copiable values, CR 208.2b, 613.2a), asked a second time as it turns face up: the morph declaration
// carries the same question (game.FaceDownCast.AsTurnedFaceUpChoice), put before
// the turned-face-up event on every route up, CR 708.11. Face down it is the
// vanilla 2/2 (CR 708.2a) and makes no choice; cast face up it asks as it enters
// (CR 614.12). There is never a moment on the battlefield with the printed */*.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "ed47dd31-f7cd-4ecb-960f-470cb8f4ed3c",
		Name:             "Aquamorph Entity",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.AsTurnedFaceUpChoosing(effects.Morph("{2}{U}"), "Aquamorph Entity", aquamorphEntityTall, aquamorphEntityWide)},
		AsEnters:         effects.ChooseOptionAsEnters("Aquamorph Entity", aquamorphEntityTall, aquamorphEntityWide),
		EntryForms: []game.EntryForm{
			{Word: aquamorphEntityTall, SetsPT: true, Power: 5, Toughness: 1},
			{Word: aquamorphEntityWide, SetsPT: true, Power: 1, Toughness: 5},
		},
		// Read only by a permanent saved before EntryForms (#9427), which
		// kept its word. Never removed: a restore counts the rows (#522).
		Static: []game.StaticAbility{
			effects.StaticWhenChosen(aquamorphEntityTall, effects.GapB53SelfBasePT(5, 1, "This creature is a 5/1.")),
			effects.StaticWhenChosen(aquamorphEntityWide, effects.GapB53SelfBasePT(1, 5, "This creature is a 1/5.")),
		},
	})
}
