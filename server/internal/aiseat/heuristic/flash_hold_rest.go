package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// flash_hold_rest.go is Config.FlashHoldCastsTheRest (#7733): the flash
// hold's pass does not throw away the bot's sorcery-speed casts.
//
// flashToEndStep (flash_hold.go, #6680) turns the bot's own main-phase
// decision into a pass when the line's only cast is a flash creature or
// an instant token maker. The held card keeps: it can still be cast in
// the end step before the bot's turn, or on a later turn. Whatever else
// the pass leaves in hand that can only be cast at sorcery speed can't be
// cast again before the bot's next turn. In data60's 64 games the hold
// passed whole turns that way. Seed 7910001: on 3 and then 1 life with an
// empty board and 10–11 untapped lands, Ancient Stone Idol was held for
// three turns while Esix, Detective of the Month, Loran of the Third
// Path, Pendant of Prosperity and Den Protector stayed in hand. Seed
// 7910100: on 2 life, Singer of Swift Rivers was held over Seafloor
// Oracle and Merfolk Sovereign. The hold often got nothing for it
// either: the mana it kept went on other instants and Clue cracks in the
// opponents' turns, and 19 of the 36 held cards were still in hand at
// the bot's next turn.
//
// So with the switch on, when the decision is that pass, the best other
// cast on offer that can only be cast at sorcery speed and is priced
// above PassThreshold is cast first. The next window decides the hold
// again, with what mana is left. A land drop on offer goes first
// (LandBeforeHold, land_hold.go, #6787): its mana pays toward both, and
// the cast comes in the next window. Off (BaselineConfig, and
// `heuristic-without:FlashHoldCastsTheRest` in the arena) the pass
// stands, as before.
//
// With Config.FlashHoldRestKeepsMana (#8200) a cast that would leave the
// held card unpayable is skipped when half the held card's price is still
// worth more than it (spendsFlashHold): the hold is kept for that card,
// and it can't be cast without the mana. data60 noted it on #7733 (7911006, round 12: On the Trail left 8
// of the 10 mana a held Ancient Stone Idol needed). data90's seed
// 9090306, round 11: at 3 life, Mirko from the command zone (+4.89) left
// 3 untapped lands beside a held Ancient Stone Idol (+16.12), which was
// never on offer in the opponents' turns, and the seat died with it in
// hand. With no cast left the pass stands.

// castBeforeFlashHold returns the cast to make in place of the pass that
// flashToEndStep made of the decision held (the flash card's cast).
func (p *Policy) castBeforeFlashHold(st *state, moves []legal.Move, held, pass aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.FlashHoldCastsTheRest || !st.sorcerySpeed || held.Index < 0 || held.Index >= len(moves) ||
		len(st.generalVals) != len(moves) {
		return pass, false
	}
	heldCard := decode[castParams](moves[held.Index].Params).InstanceID
	keep, keepOK := p.flashHoldKeep(st, moves, held.Index)
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		m := moves[i]
		if m.Kind == legal.KindLand && st.generalVals[i] > p.cfg.PassThreshold {
			return pass, false
		}
		if i == held.Index || m.Kind != legal.KindCast || p.instantSpeed(st, m) {
			continue
		}
		if decode[castParams](m.Params).InstanceID == heldCard {
			continue
		}
		if v := st.generalVals[i]; v > bestVal && (!keepOK || !p.spendsFlashHold(st, m, v, keep)) {
			best, bestVal = i, v
		}
	}
	if best < 0 {
		return pass, false
	}
	return aiseat.Decision{
		Index:  best,
		Reason: fmt.Sprintf("cast before the flash hold (+%.2f), %s", bestVal, pass.Reason),
	}, true
}

// flashHoldKeep is the held flash card's cast, priced, for
// Config.FlashHoldRestKeepsMana; false with the switch off or no cost to
// read.
func (p *Policy) flashHoldKeep(st *state, moves []legal.Move, held int) (heldCast, bool) {
	if !p.cfg.FlashHoldRestKeepsMana {
		return heldCast{}, false
	}
	return p.heldCastOf(st, moves, held, st.generalVals[held])
}

// spendsFlashHold reports whether cast m, priced v, leaves the held card
// unpayable while that card's hold is worth more (#8200). As for
// takeSpendsHeld (held_spend.go), the hold is worth holdRemovalShare of
// the card's price: the card is not lost when the mana is spent, only
// the chance to cast it before the bot's next turn. So #7733's own case,
// two {1}{R} creatures on three Mountains, still casts the one with no
// flash.
func (p *Policy) spendsFlashHold(st *state, m legal.Move, v float64, keep heldCast) bool {
	if holdRemovalShare*keep.value <= v {
		return false
	}
	cost, ok := p.moveCost(st, m)
	if !ok || cost.total() == 0 {
		return false
	}
	return costLeavesHeld(st.manaAvailable(p.manaModel(st)), cost, keep.cost)
}
