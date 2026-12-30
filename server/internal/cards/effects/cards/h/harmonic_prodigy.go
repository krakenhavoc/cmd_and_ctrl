package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Harmonic Prodigy — Creature — Human Wizard {1}{R}, 1/3:
//
//	"Prowess (Whenever you cast a noncreature spell, this creature gets
//	 +1/+1 until end of turn.)
//	 If a triggered ability of a Shaman or another Wizard you control
//	 triggers, that ability triggers an additional time."
//
// Prowess is the canonical engine keyword (game/prowess.go), declared
// through PrintedKeywords like Pinnacle Monk. The second line is Roaming Throne's doubler shape (DoublesAbilitiesOf
// with SourceMatch): the source must be a Shaman (the Prodigy itself
// qualifies only if some effect makes it one) or a Wizard other than
// the Prodigy, and the default controller check keeps it to creatures
// you control. Types are read from the source's last-known
// characteristics, so a changeling counts and a dies-trigger is judged
// by what the creature was on the battlefield. Two Prodigies each
// double the other's triggers, giving three copies, as the rules say.
//
// No simplification.
func init() {
	d := effects.DoublesAbilitiesOf(nil, effects.DoublesAbilitiesOfOptions{
		SourceMatch: func(_ *game.Game, q game.TriggerDoublingQuery) bool {
			src := effects.CharacteristicCard(q.Source.InstanceID, q.Source, q.SourceLKI)
			// "Shaman" and "Wizard" are words of the Prodigy's text
			// (CR 612.2, #3984).
			if src.HasSubtype(q.Doubler.TextSubtype("Shaman")) {
				return true
			}
			return q.Source.InstanceID != q.Doubler.InstanceID && src.HasSubtype(q.Doubler.TextSubtype("Wizard"))
		},
	})
	d.Label = "Harmonic Prodigy"
	// SourceMatch reads only the source's subtypes, never a power or
	// toughness, so the Prodigy's own prowess can't change what it
	// doubles (#8671).
	d.ReadsNoPowerToughness = true
	effects.Register(effects.Spec{
		OracleID:        "2e2ace5b-4018-43af-8e72-ebafec1a7739",
		Name:            "Harmonic Prodigy",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordProwess},
		// #10226: the heuristic reads the doubler, so it counts the draws
		// of a Wizard's cast trigger (Archmage Emeritus) against its library.
		Purpose:         game.Purpose{WizardExtraTriggers: 1},
		TriggerDoublers: []game.TriggerDoubler{d},
	})
}
