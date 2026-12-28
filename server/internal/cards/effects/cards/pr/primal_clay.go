package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The three forms of a Primal Clay, as the anchor words its "as this creature
// enters" prompt offers (ADR 0071): the printed text.
const (
	primalClayThree = "3/3 artifact creature"
	primalClayFlyer = "2/2 artifact creature with flying"
	primalClayWall  = "1/6 Wall artifact creature with defender"
)

// Primal Clay — Artifact Creature — Shapeshifter {4}, */* (Magic 2013, S82 OLD, #5568):
//
//	"As this creature enters, it becomes your choice of a 3/3 artifact
//	 creature, a 2/2 artifact creature with flying, or a 1/6 Wall artifact
//	 creature with defender in addition to its other types."
//
// Corrupted Shapeshifter's as-enters choice: the form chosen is written onto
// the creature's copiable values (EntryForms, CR 208.2b, 613.2a), the third
// with the Wall subtype ("in addition to its other types": it stays a
// Shapeshifter and an artifact creature). There is never a moment on the
// battlefield with the printed */* (CR 614.12); counters and anthems apply on
// top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dccf2ca8-8c87-41c9-8373-351859396d05",
		Name:         "Primal Clay",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Primal Clay", primalClayThree, primalClayFlyer, primalClayWall),
		EntryForms: []game.EntryForm{
			{Word: primalClayThree, SetsPT: true, Power: 3, Toughness: 3},
			{Word: primalClayFlyer, SetsPT: true, Power: 2, Toughness: 2, Keywords: []string{"flying"}},
			{Word: primalClayWall, SetsPT: true, Power: 1, Toughness: 6, Keywords: []string{"defender"}, Subtypes: []string{"Wall"}},
		},
		// Read only by a permanent saved before EntryForms (#9427), which
		// kept its word. Never removed: a restore counts the rows (#522).
		Static: []game.StaticAbility{
			effects.StaticWhenChosen(primalClayThree, effects.GapB53SelfBasePT(3, 3, "This creature is a 3/3 artifact creature.")),
			effects.StaticWhenChosen(primalClayFlyer, effects.GapB53SelfBasePT(2, 2, "This creature is a 2/2 artifact creature with flying.")),
			effects.StaticWhenChosen(primalClayFlyer, effects.GapB53SelfKeyword("flying")),
			effects.StaticWhenChosen(primalClayWall, effects.GapB53SelfBasePT(1, 6, "This creature is a 1/6 Wall artifact creature with defender.")),
			effects.StaticWhenChosen(primalClayWall, effects.S82OldB429SelfAlsoSubtype("This creature is a Wall in addition to its other types.", "Wall")),
			effects.StaticWhenChosen(primalClayWall, effects.GapB53SelfKeyword("defender")),
		},
	})
}
