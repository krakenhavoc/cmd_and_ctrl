package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// sacrifice_draws.go — #10253 (Config.SacrificeDrawsReadLibrary): the
// draws the bot's own "whenever you sacrifice a permanent, draw" rows take
// for each permanent a move sacrifices.
//
// data179's seed 17911306: wubrg-dragons had Korvold, Fae-Cursed King out
// ("whenever you sacrifice a permanent, put a +1/+1 counter on Korvold and
// draw a card"). At a library of 1 it answered Ziatora's "sacrifice another
// creature?" yes, and Korvold drew the last card. At a library of 0 it cast
// Utter End with casualty 1 over the plain cast, and Korvold's draw from
// the empty library lost it the game at 19 life (CR 704.5b). Korvold's row
// declared nothing, so no library check saw the draws the bot's own
// sacrifices set off.
//
// The row now declares Fires `you_sacrifice` and Draws 1. With the switch,
// each permanent a move sacrifices draws what the bot's own such rows draw:
// a row that sacrifices its source, the permanents a cost or a casualty
// names, a mana ability's sacrifice and the Treasures the payment has to
// crack (#7023's estimate, sacrifice_punisher.go), and each permanent named
// in answer to a declared "you may sacrifice" prompt. A move whose
// sacrifices draw past the library, the bot's own stack's draws taken off
// first, is refused as libraryDraws refuses a declared draw past it.

// ownSacrificeDraws is the cards the bot's own you_sacrifice rows draw it
// for each permanent it sacrifices.
func (st *state) ownSacrificeDraws() int {
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "you_sacrifice" {
				n += max(r.Purpose.Draws, 0)
			}
		}
	}
	return n
}

// sacrificesDeckOwnLibrary reports whether sacrificing n permanents draws
// the bot past its library through its own you_sacrifice rows.
func (p *Policy) sacrificesDeckOwnLibrary(st *state, n int) bool {
	if !p.cfg.SacrificeDrawsReadLibrary || n <= 0 || st.seat == nil {
		return false
	}
	each := st.ownSacrificeDraws()
	if each <= 0 {
		return false
	}
	_, decks := p.libraryDraws(st, float64(n*each))
	return decks
}

// moveSacrifices is how many permanents move m sacrifices: its cost's, its
// casualty's, a self-sacrificing row's source, a mana ability's, and the
// Treasures its payment cracks.
func (st *state) moveSacrifices(m legal.Move) int {
	seen := map[string]bool{}
	add := func(id string) {
		if id != "" {
			seen[id] = true
		}
	}
	switch m.Kind {
	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		if src := st.bf[cp.SourceCardID]; src != nil {
			if row := activatedRow(src, cp.AbilityIndex); row != nil && row.SacrificeSelf {
				add(cp.SourceCardID)
			}
		}
		for _, id := range cp.SacrificeIDs {
			add(id)
		}
	case legal.KindCast:
		for _, id := range decode[castParams](m.Params).SacrificeIDs {
			add(id)
		}
	case legal.KindMana:
		for _, id := range manaSacrificeIDs(m) {
			add(id)
		}
		return len(seen)
	default:
		return 0
	}
	return len(seen) + st.paymentSacrifices(m, seen)
}

// paymentSacrifices is the self-sacrificing mana sources (a Treasure, a
// Gold) m's payment cracks: the mana beyond the bot's untapped repeatable
// sources, at most the ones it has. It is #7023's estimate: the
// auto-tapper spends a source that sacrifices itself last.
func (st *state) paymentSacrifices(m legal.Move, skip map[string]bool) int {
	need := st.manaSpentBy(m)
	if need <= 0 {
		return 0
	}
	repeatable, crackable := 0, 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Tapped || skip[c.InstanceID] {
			continue
		}
		if r := repeatableMana(c); r > 0 {
			repeatable += r
			continue
		}
		if sacrificesForMana(c) {
			crackable++
		}
	}
	return min(max(need-repeatable, 0), crackable)
}

// refuseSacrificeDecking is valueOf's answer for a move whose sacrifices
// draw the bot past its library: suicide, as a draw past it is.
func (p *Policy) refuseSacrificeDecking(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if !p.cfg.SacrificeDrawsReadLibrary || v <= suicideValue {
		return v, reason
	}
	if p.sacrificesDeckOwnLibrary(st, st.moveSacrifices(m)) {
		return suicideValue, "its sacrifices would draw past its library (#10253)"
	}
	return v, reason
}

// sacrificePromptDecks reports whether naming these permanents in answer
// to a "you may sacrifice" prompt draws the bot past its library.
func (p *Policy) sacrificePromptDecks(st *state, named []string) bool {
	return p.sacrificesDeckOwnLibrary(st, len(named))
}
