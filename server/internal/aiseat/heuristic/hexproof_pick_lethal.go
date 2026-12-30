package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// hexproof_pick_lethal.go is Config.LethalPickOverHexproof (#10160,
// judged141): a now-or-never pick doesn't keep the card from a held pick
// that kills the bot.
//
// #10007 (hold_untap_hexproof.go) leaves a removal cast at a tapped
// Dragonlord Ojutai, which can be targeted only until its controller's
// untap, rather than letting atBestPick move it to the card's best held
// pick: that pick can still be answered on the turn the hold waits for.
// In seed 14110302 (round 11, seq 1763) atraxa-superfriends was on 8 life
// with no creature, across from Wan Shi Tong, Librarian, an 8/8 flier
// that had hit it for 8 the round before. It held Assassin's Trophy at
// Wan Shi Tong (+21.68) and Beast Within too, and its line cast the Trophy
// at the tapped Ojutai (+6.39). The counter war over it spent the rest of
// its mana, Wan Shi Tong took Lightning Greaves and swung, and the seat
// was eliminated. When the held pick's next attack alone is the bot's
// life, losing the hold's window (shroud, a counter, mana spent: #6770)
// loses the game, so the card goes at that pick now.

// heldPickKillsAlone reports whether cast m's picks include an opposing
// creature whose combat power reaches the bot's life that none of the
// bot's creatures could block.
func (p *Policy) heldPickKillsAlone(st *state, m legal.Move) bool {
	if !p.cfg.LethalPickOverHexproof || m.Kind != legal.KindCast || st.myEval == nil || st.myEval.Life <= 0 {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return false
	}
	for _, t := range spellTargets(card, cp) {
		if t.Kind != "card" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || !isCreature(c) || hasKeyword(c, "defender") || combatPower(c) < st.myEval.Life {
			continue
		}
		blocked := false
		for i := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[i]
			if b.Controller == st.me && isCreature(b) && couldBlock(st, st.me, c, b) {
				blocked = true
				break
			}
		}
		if !blocked {
			return true
		}
	}
	return false
}
