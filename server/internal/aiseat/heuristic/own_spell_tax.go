package heuristic

import (
	"bytes"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// own_spell_tax.go is Config.CastWaitsBesideOwnSpell (#10162): a cast
// waits while the bot's own spell is on the stack and an opponent could
// still answer it, so the mana stays for a pay-unless counter's tax.
//
// judged141's replay of seed 14110302 (round 11): heuristic2 on 8 life,
// with no creatures, cast Assassin's Trophy at an 8/8 flying Wan Shi
// Tong (seq 1763). With the Trophy on the stack it got priority back and
// cast Beast Within at a tapped Dragonlord Ojutai (+1.63, seq 1764).
// heuristic3 had untapped Islands and Flusterstorm, Muddle the Mixture,
// Dispel and Arcane Denial in hand: Flusterstorm (its storm count raised
// by the second spell) taxed the Trophy, the bot paid one copy's {1} and
// not the next, the Trophy was countered, and Wan Shi Tong killed it.
//
// castWaitsForOwnStack (cast_own_stack.go, #6696) holds a cast while only
// the bot's own items are on the stack and one of them adds mana or
// cards. This widens it to the bot's key spell: with only the bot's own
// items on the stack, a cast waits when all of:
//
//   - one of them is a spell aimed at opposing permanents, worth X: the
//     board value of the permanents it targets (the Trophy at an 8/8
//     flier). A spell with no such target (a wipe, a creature) is no key
//     spell here: Dawn's Truce over the bot's own Supreme Verdict is cast
//     in response, as it must be (judged-9f5bd00a-1145-s1);
//   - the cast is priced below ownSpellTaxShare of X (Beast Within at
//     +1.63 beside the Trophy);
//   - some live opponent has a card in hand and an untapped mana source,
//     so it could still answer the key spell.
//
// Nothing on the stack is there to answer, and priority comes back once
// the bot's items resolve (CR 117.3b), with the same cast on offer and the
// mana still there. What waiting saves is the mana a pay-unless counter
// (Flusterstorm, Spell Pierce, Mana Leak) taxes the key spell with (CR
// 118.12), and the second spell a counter or storm count could feed on.

// ownSpellTaxShare is the share of the key spell's worth below which a
// second cast waits beside it.
const ownSpellTaxShare = 0.5

// ownSpellTaxWaits reports whether cast m waits beside the bot's own
// spell on the stack (Config.CastWaitsBesideOwnSpell). The caller has
// checked that every stack item is the bot's own.
func (p *Policy) ownSpellTaxWaits(st *state, m legal.Move) bool {
	if !p.cfg.CastWaitsBesideOwnSpell || m.Kind != legal.KindCast || st.view == nil {
		return false
	}
	key := 0.0
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			return false
		}
		if it.Kind != "spell" {
			continue
		}
		worth := 0.0
		for _, t := range it.Targets {
			if c := st.bf[t.ID]; t.Kind == "card" && c != nil && c.Controller != st.me && !st.shareTeam(c.Controller, st.me) {
				worth += st.permanentValue(c)
			}
		}
		key = max(key, worth)
	}
	v, ok := st.moveValue(m)
	if key <= 0 || !ok || v >= ownSpellTaxShare*key {
		return false
	}
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.Hand <= 0 || st.shareTeam(o.ID, st.me) {
			continue
		}
		if st.untappedManaOf(o.ID) > 0 {
			return true
		}
	}
	return false
}

// untappedManaOf is the mana seat's untapped permanents make now.
func (st *state) untappedManaOf(seat string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == seat && !c.Tapped {
			n += repeatableMana(c)
		}
	}
	return n
}

// moveValue is the general decision's price for move m in this window,
// and false when the window has not priced it.
func (st *state) moveValue(m legal.Move) (float64, bool) {
	if len(st.generalVals) != len(st.landChoices) {
		return 0, false
	}
	for i := range st.landChoices {
		c := &st.landChoices[i]
		if c.Kind == m.Kind && c.Label == m.Label && bytes.Equal(c.Params, m.Params) {
			return st.generalVals[i], true
		}
	}
	return 0, false
}
