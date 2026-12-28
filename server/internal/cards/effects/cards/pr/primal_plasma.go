package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The three forms of a Primal Plasma, as the anchor words its "as this
// creature enters" prompt offers (ADR 0071): the printed text.
const (
	primalPlasmaThree = "3/3 creature"
	primalPlasmaFlyer = "2/2 creature with flying"
	primalPlasmaWall  = "1/6 creature with defender"
)

// Primal Plasma — Creature — Elemental Shapeshifter {3}{U}, */* (Planechase
// 2012, S82 OLD gap batch c017, #5569):
//
//	"As this creature enters, it becomes your choice of a 3/3 creature, a 2/2
//	 creature with flying, or a 1/6 creature with defender."
//
// Primal Clay's as-enters choice without its artifact type or Wall subtype:
// the form is written onto the creature's copiable values (EntryForms, CR
// 208.2b, 613.2a). There is never a moment on the battlefield with the printed
// */* (CR 614.12); counters and anthems apply on top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "540c5225-845e-4498-baae-0fbb836c1f38",
		Name:         "Primal Plasma",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Primal Plasma", primalPlasmaThree, primalPlasmaFlyer, primalPlasmaWall),
		EntryForms: []game.EntryForm{
			{Word: primalPlasmaThree, SetsPT: true, Power: 3, Toughness: 3},
			{Word: primalPlasmaFlyer, SetsPT: true, Power: 2, Toughness: 2, Keywords: []string{"flying"}},
			{Word: primalPlasmaWall, SetsPT: true, Power: 1, Toughness: 6, Keywords: []string{"defender"}},
		},
		// Read only by a permanent saved before EntryForms (#9427), which
		// kept its word. Never removed: a restore counts the rows (#522).
		Static: []game.StaticAbility{
			effects.StaticWhenChosen(primalPlasmaThree, effects.GapB53SelfBasePT(3, 3, "This creature is a 3/3 creature.")),
			effects.StaticWhenChosen(primalPlasmaFlyer, effects.GapB53SelfBasePT(2, 2, "This creature is a 2/2 creature with flying.")),
			effects.StaticWhenChosen(primalPlasmaFlyer, effects.GapB53SelfKeyword("flying")),
			effects.StaticWhenChosen(primalPlasmaWall, effects.GapB53SelfBasePT(1, 6, "This creature is a 1/6 creature with defender.")),
			effects.StaticWhenChosen(primalPlasmaWall, effects.GapB53SelfKeyword("defender")),
		},
	})
}
