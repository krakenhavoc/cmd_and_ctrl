package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_kept.go is #9993's Config.OneShotKeepsBestRow. Ransom Note
// ("When this artifact enters, surveil 1. {2}, Sacrifice this artifact:
// Choose one — cloak the top card of your library; goad target creature;
// or draw a card.") does nothing on the battlefield but that row, like a
// Clue. Its draw bullet was priced at the row's purpose (1.20 on
// judged-dd718204-901-s2's board) and charged the Note's whole board value
// for the sacrifice (selfSacrificeCost: 2.20), so it netted −1.00 and lost
// to passing in every window crackedFree (one_shot.go) does not cover. It
// never covers the Note: its spent enters trigger keeps it from being a
// oneShotSource, and its goad bullet makes it a oneShotAnswer. With #9698
// pricing the goad bullet as a goad, the Note was never activated (0 of
// 568 offers, bot306's 2HG table).
//
// What keeping such a permanent is worth is the use it keeps: making the
// same bullet later. A bullet with no target (the draw, the cloak) does
// the same whenever it is made, so keeping it is worth that bullet made
// next turn, PlanNextTurnDiscount of what it is worth now, when that is
// less than the board value. A targeted bullet (the goad) is an answer,
// which waits for a better pick as #6719's do, and keeps paying the board
// value.
//
// It applies only where crackedFree never does: to a one-shot whose
// spent enters row keeps it from being a oneShotSource, or whose answer
// bullet makes it a oneShotAnswer. A Clue or the Bauble still waits for
// a leftover window. It applies in the bot's own main phase with an
// empty stack, and only to mana a held instant or flash card does not
// need (heldInstantMana): the activation does not eat a held answer's
// mana, as one_shot.go's leftover rule doesn't. The casts in hand compete
// by price.
//
// A spent one-shot is a oneShotSource, or one whose only other rows are
// triggered rows that trigger only as it enters or are spent
// (protocol.AbilityRowView.Enters, Spent, #7619): those have done their
// work once it is on the battlefield.

// spentOneShot reports whether c is a permanent whose only use left is a
// row that sacrifices it (see the file comment).
func (st *state) spentOneShot(c *protocol.CardView) bool {
	if st.oneShotSource(c) {
		return true
	}
	if c == nil || c.Controller != st.me || c.IsCommander || isLand(c) || isCreature(c) ||
		len(c.ManaAbilities) > 0 || len(c.ActivatedAbilities) == 0 || c.AttachedTo != nil {
		return false
	}
	for i := range c.ActivatedAbilities {
		if !c.ActivatedAbilities[i].SacrificeSelf {
			return false
		}
	}
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind != "activated" && (r.Kind != "triggered" || !(r.Enters || r.Spent)) {
			return false
		}
	}
	return true
}

// keptOneShotCost is what an untargeted bullet of a spent one-shot's own
// sacrifice row pays for the source when ok (Config.OneShotKeepsBestRow):
// the same bullet made next turn, for a bullet worth v now.
func (p *Policy) keptOneShotCost(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, m legal.Move, targets int, v float64) (float64, bool) {
	if !p.cfg.OneShotKeepsBestRow || row == nil || !row.SacrificeSelf || targets > 0 || v <= 0 ||
		!st.myTurn || !st.sorcerySpeed || st.seat == nil || !st.spentOneShot(src) {
		return 0, false
	}
	if st.oneShotSource(src) && !st.oneShotAnswer(src) {
		// crackedFree's leftover windows already take it (a Clue, the
		// Bauble, which gains nothing by going early).
		return 0, false
	}
	open := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool)
	if open-st.manaSpentBy(m) < st.heldInstantMana(open) {
		return 0, false
	}
	return p.cfg.PlanNextTurnDiscount * v, true
}
