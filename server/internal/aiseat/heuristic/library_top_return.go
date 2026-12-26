package heuristic

import "strings"

// library_top_return.go is Config.PriceLibraryTopReturns (#8415): an
// activation that puts a card from the bot's own graveyard on top of its
// library is priced as a card to the top of the library, not as a card
// returned to hand.
//
// Hall of Heliod's Generosity's "{1}{W}, {T}: Put target enchantment card
// from your graveyard on top of your library" and Academy Ruins' artifact
// row declare no purpose. Their graveyard target took cardTargetValue's
// return-to-hand price, the card's whole board value, so with six mana in
// its own main phase the bot put Fear of Sleep Paralysis on top (+11.80)
// over casting Demon of Fate's Design (+9.69), and the Hall and its {1}{W}
// took the mana the Demon needed (judged87 `T1-01`,
// judged-588aff0b-1117-s0, seed 8787100 round 7).
//
// A card on top of the library is the bot's next draw in place of an
// unknown one: no card reaches the hand this turn. A tutor to the top is
// priced the same way, TutorWeight hands (purpose.go), so each card is
// worth that here, and never more than its return to hand would be (a
// zero-mana Ornithopter stays cheap). Its mana and tap are charged as
// every activation's are.

// libraryTopRowLabel is what the rows' labels say. A label is what the
// policy can read: no such row declares a purpose.
const libraryTopRowLabel = "from your graveyard on top of your library"

// libraryTopReturnValue prices one such activation (see the file
// comment). ok is false for any other activation, or with the switch off.
func (p *Policy) libraryTopReturnValue(st *state, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceLibraryTopReturns || len(cp.Targets) == 0 {
		return 0, "", false
	}
	src := st.bf[cp.SourceCardID]
	row := rowAt(src, cp.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || !strings.Contains(strings.ToLower(row.Label), libraryTopRowLabel) {
		return 0, "", false
	}
	top := st.w.Hand * p.cfg.TutorWeight
	v := p.cfg.ActivateBase
	for _, t := range cp.Targets {
		c := st.graveyard[t.ID]
		if c == nil || c.Owner != st.me {
			return 0, "", false
		}
		v += min(top, st.cardTargetValue(p.cfg, t.ID))
	}
	return v, "activate (a graveyard card to the top of the library)", true
}
