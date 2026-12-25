package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// survive_save.go is #6789 (Config.SurviveSavesByThreat): a `survive`
// row on the bot's own creature priced by the threat it answers, as
// answerSaveOthers already prices one that saves the bot's other
// creatures (#2939 gap 3).
//
// answerSave priced every `survive` row at the whole creature against
// any stack item that would remove it. On wide table D (seed 9062, turn
// 6) Mondrak, Glory Dominus answered Deadly Rollick, an exile, by
// sacrificing a Cat and a Human for an indestructible counter, then
// sacrificed two Myr and paid 4 life for a second counter it already
// had the keyword from, and was exiled anyway: four creatures and 4
// life for nothing. Two corrections:
//
//   - A keyword counter the creature already has the keyword for saves
//     nothing (redundantKeywordCounter, CR 122.1b): the second
//     activation.
//   - A declared sweep that exiles, sacrifices, bounces or shrinks the
//     creature (threats.beyondDestroy) is not answered by indestructible
//     or regeneration, so it saves nothing: answerSaveOthers' rule.
//
// The first activation: Deadly Rollick now declares RemovesByExile, as
// do the other single-target exile spells of the curated and wide decks
// (Swords to Plowshares, Path to Exile, Utter End, …), and a targeted
// spell that declares it is beyondDestroy too. A targeted item that
// declares nothing (a Murder) still prices the whole creature, so an
// Albino Troll still regenerates against it (ADR 0142's labelled
// position).
func (p *Policy) surviveSave(src *protocol.CardView, row *protocol.ActivatedAbilityView, t threats, saved float64) (float64, string, bool) {
	if p.cfg.BlinkSurvivesTargetsOnly && row.Purpose != nil && row.Purpose.SurviveBlinksSelf {
		return blinkSave(t, saved)
	}
	if redundantKeywordCounter(src, row.Index) || t.beyondDestroy {
		return 0, "", false
	}
	return saved, "answer: survive it", true
}
