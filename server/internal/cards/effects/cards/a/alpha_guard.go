package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Alpha Guard — Creature — Elf Employee {1}{G}, 1/2 (Unfinity, #6479 f158):
//
//	"When this creature enters, choose a letter.
//	 {T}: Untap another target permanent whose name starts with the chosen
//	 letter."
//
// "Choose a letter" is an as-enters option pick of the twenty-six, stored as
// the permanent's chosen option; the untap ability exists once per letter,
// each gated on its own word (ADR 0071), so only the chosen letter's row is
// on the permanent and its target clause names that letter. The choice is
// made as it enters, which is how the engine asks every enters-time choice;
// nothing can respond between the two. The name is read as the layers have it.
//
// No simplification.
func init() {
	var rows []effects.ActivatedAbility
	for _, letter := range effects.LetterWords() {
		rows = append(rows, effects.ActivatedAbility{
			Label:      "{T}: Untap another target permanent whose name starts with the chosen letter.",
			Cost:       effects.TapCost(),
			ActiveWhen: effects.ChosenIs(letter),
			Targets:    effects.Beneficial(effects.Another(effects.TargetPermanent("another target permanent whose name starts with "+letter, effects.F158NameStartsWith(letter)))),
			Effect:     effects.UntapFirstLegalTarget,
		})
	}
	effects.Register(effects.Spec{
		OracleID:     "5337b747-dc69-4fe4-9899-c1374e22aa79",
		Name:         "Alpha Guard",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Alpha Guard", effects.LetterWords()...),
		Activated:    rows,
	})
}
