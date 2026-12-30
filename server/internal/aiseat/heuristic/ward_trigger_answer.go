package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_trigger_answer.go is #10224 (data175): the bot's own trigger, aimed
// at an opponent's permanent whose ward asks for life, agrees with the
// ward's confirm. #10223 (ward_activate.go) is the same for an activation.
//
// Two halves:
//
//   - The confirm reads the trigger's own answer. myHarmTargets
//     (ward_agrees.go, Config.WardPaysForHarm) counts a triggered item of
//     the bot's whose ROW declares `remove` or ExilesUntilLeaves, as
//     wardOwnRemovalValue reads a card's `remove`. Before, only the card's
//     purpose and enters rows counted, so in seed 17510203 (round 10)
//     Summon: Ixion's chapter I ("exile target creature an opponent
//     controls until this Saga leaves the battlefield"), its row declaring
//     ExilesUntilLeaves, picked Valgavoth, Harrower of Souls ("Ward—Pay 2
//     life") and the bot, on 27 life, declined the 2 life at -4.14: the
//     plain confirm charged the life at what the next attack leaves
//     (confirm_life_attack.go), and that attack counted Valgavoth, the
//     creature the chapter would exile.
//   - The pick reads the confirm. Under Config.PriceUnpaidWard a trigger's
//     pick of a permanent whose ward the bot can't pay is no pick
//     (ward_targets.go). With Config.CastReadsWardAnswer a pick whose
//     ward's life the confirm would then decline is no pick either
//     (wardLifeDeclined, the cast's reading): Junk Winder's tap
//     (17511306, turn 32) and Vengeful Ancestor's goad (17511309, turn 37)
//     picked Valgavoth and then let the ward counter the trigger.
//
// No new switch: the confirm half is WardPaysForHarm's and the pick half
// needs both PriceUnpaidWard and CastReadsWardAnswer, the switches whose
// readings it extends.

// rowTakesPick reports whether a row's declared purpose takes its pick off
// the battlefield: a declared `remove`, or an exile until the source leaves.
func rowTakesPick(pv *protocol.PurposeView) bool {
	return pv != nil && (purposeRemoves(pv) || pv.ExilesUntilLeaves)
}

// triggerItemAnswers reports whether triggered item it, from src, comes from
// a row of src that answers its picks (rowTakesPick).
func triggerItemAnswers(src *protocol.CardView, it *protocol.StackItemView) bool {
	if src == nil || it.Kind != "triggered" {
		return false
	}
	// An enters row is read by entersAnswer and, for an exile, by
	// WardPaysForEntersExile (ward_enters_exile.go), before this.
	r := triggeredRowOf(src, it)
	return r != nil && !r.Enters && rowTakesPick(r.Purpose)
}

// pickRowAnswers reports whether the bot's own trigger asking pick_target
// ch comes from a row that answers its pick: the row its SharedTargetKey
// names, else its source's only triggered row.
func (st *state) pickRowAnswers(ch *protocol.PendingChoiceView) bool {
	if ch == nil {
		return false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false
	}
	rows := triggeredRows(src)
	for _, r := range rows {
		if keyNamesRow(ch.SharedTargetKey, r.Label) {
			return rowTakesPick(r.Purpose)
		}
	}
	return len(rows) == 1 && rowTakesPick(rows[0].Purpose)
}

// dropDeclinedWard drops the picks of the bot's trigger whose ward asks
// for life the bot's confirm would then decline (wardLifeDeclined).
func (p *Policy) dropDeclinedWard(st *state, ch *protocol.PendingChoiceView, targets []targetRef) []targetRef {
	if !p.cfg.CastReadsWardAnswer || st.myEval == nil || ch == nil || ch.PickTarget == nil || ch.PickTarget.Beneficial {
		return targets
	}
	removes := p.cfg.WardPaysForRemoval && p.cfg.WardPaysForHarm && st.pickRowAnswers(ch)
	var out []targetRef
	for _, t := range targets {
		if t.Kind != "player" && p.wardLifeDeclined(st, legal.Move{}, []targetRef{t}, removes) {
			continue
		}
		out = append(out, t)
	}
	return out
}
