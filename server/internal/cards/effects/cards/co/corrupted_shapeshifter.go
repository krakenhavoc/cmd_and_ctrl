package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The three forms of a Corrupted Shapeshifter, as the anchor words its
// "as this creature enters" prompt offers (ADR 0071) — the printed text.
const (
	corruptedShapeshifterFlier  = "3/3 creature with flying"
	corruptedShapeshifterWall   = "2/5 creature with vigilance"
	corruptedShapeshifterDefend = "0/12 creature with defender"
)

// Corrupted Shapeshifter — Creature — Eldrazi Shapeshifter {3}{U}, */*
// (Modern Horizons 3):
//
//	"Devoid (This card has no color.)
//	 As this creature enters, it becomes your choice of a 3/3 creature
//	 with flying, a 2/5 creature with vigilance, or a 0/12 creature with
//	 defender."
//
// The choice is made as the creature enters, so there is never a moment
// on the battlefield with the printed */* (CR 614.12): it is Frostcliff
// Siege's prompt (ChooseOptionAsEnters), and the form chosen is written onto
// the permanent's copiable values (EntryForms, CR 208.2b, 613.2a). So a
// permanent already on the battlefield that becomes a copy of it is that
// form, and one that enters as a copy of it has that form's keyword and
// chooses again (its rulings). Counters and anthems apply on top.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5c4cbf1c-95ee-4555-8351-ea962e17ae1f",
		Name:            "Corrupted Shapeshifter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDevoid},
		AsEnters: effects.ChooseOptionAsEnters("Corrupted Shapeshifter",
			corruptedShapeshifterFlier, corruptedShapeshifterWall, corruptedShapeshifterDefend),
		EntryForms: []game.EntryForm{
			{Word: corruptedShapeshifterFlier, SetsPT: true, Power: 3, Toughness: 3, Keywords: []string{"flying"}},
			{Word: corruptedShapeshifterWall, SetsPT: true, Power: 2, Toughness: 5, Keywords: []string{"vigilance"}},
			{Word: corruptedShapeshifterDefend, SetsPT: true, Power: 0, Toughness: 12, Keywords: []string{"defender"}},
		},
		// Read only by a permanent saved before EntryForms (#9427), which
		// kept its word. Never removed: a restore counts the rows (#522).
		Static: []game.StaticAbility{
			effects.StaticWhenChosen(corruptedShapeshifterFlier, effects.GapB53SelfBasePT(3, 3, "This creature is a 3/3 creature with flying.")),
			effects.StaticWhenChosen(corruptedShapeshifterFlier, effects.GapB53SelfKeyword("flying")),
			effects.StaticWhenChosen(corruptedShapeshifterWall, effects.GapB53SelfBasePT(2, 5, "This creature is a 2/5 creature with vigilance.")),
			effects.StaticWhenChosen(corruptedShapeshifterWall, effects.GapB53SelfKeyword("vigilance")),
			effects.StaticWhenChosen(corruptedShapeshifterDefend, effects.GapB53SelfBasePT(0, 12, "This creature is a 0/12 creature with defender.")),
			effects.StaticWhenChosen(corruptedShapeshifterDefend, effects.GapB53SelfKeyword("defender")),
		},
	})
}
