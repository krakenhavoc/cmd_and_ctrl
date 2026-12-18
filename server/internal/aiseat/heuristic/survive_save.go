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
// The first activation is left: Deadly Rollick declares no target
// entry, and no wire field tells a Murder from a Swords to Plowshares.
// Halving the save the way answerSaveOthers does (destroyShare) would
// also stop an Albino Troll regenerating against a Murder, ADR 0142's
// labelled position, so a targeted item still prices the whole
// creature.
func (p *Policy) surviveSave(src *protocol.CardView, row *protocol.ActivatedAbilityView, t threats, saved float64) (float64, string, bool) {
	if redundantKeywordCounter(src, row.Index) || (t.sweep && t.beyondDestroy) {
		return 0, "", false
	}
	return saved, "answer: survive it", true
}
