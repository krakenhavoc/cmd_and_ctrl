package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_before_search.go is #6696's Config.FlashBeforeSearch: a flash
// permanent that pays out "whenever an opponent searches their library"
// is cast in response to an opponent's search.
//
// flash_hold.go keeps a flash creature for the end step before the bot's
// turn, an opponent's spell on the stack being no reason to cast it. In
// judged-2474832b-1063-s2 that spell was Harrow and the card Archivist of
// Oghma: cast in response, the Archivist resolves first (CR 405.5), is on
// the battlefield for the search, and gives the bot a card and a life.
// Held, it is cast later for the same mana without them.
//
// The Archivist's row declares Fires opponent_search with what one firing
// gives. The search is read off the stack: a spell whose card declares
// searches_library, or an ability that declares the lands it puts onto the
// battlefield and searches for them (a fetch land, Evolving Wilds). With
// the switch, for each such item an opponent controls the cast gains one
// firing of the row, and it is not held (holdsFlash). A search the bot
// cannot read, an ability that tutors to hand among them, holds the card
// as before.

// flashSearchValue is what cast m's opponent_search rows give for the
// opponents' searches on the stack now; 0 with none or the switch off.
func (p *Policy) flashSearchValue(st *state, m legal.Move) float64 {
	if !p.cfg.FlashBeforeSearch || m.Kind != legal.KindCast || st.view == nil || len(st.view.StackItems) == 0 {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil || card.Unimplemented || !(isCreature(card) || isPermanentSpell(card)) {
		return 0
	}
	var once float64
	for i := range card.AbilityRows {
		if r := &card.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_search" {
			once += st.firingValue(p.cfg, r.Purpose)
		}
	}
	if once <= 0 {
		return 0
	}
	return once * float64(st.opponentSearchesOnStack())
}

// opponentSearchesOnStack counts the stack items an opponent controls
// that search their controller's library.
func (st *state) opponentSearchesOnStack() int {
	n := 0
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me || it.Controller == "" {
			continue
		}
		if it.Kind != "spell" {
			if st.abilitySearchesLibrary(it) {
				n++
			}
			continue
		}
		for j := range st.view.Stack.Cards {
			if c := &st.view.Stack.Cards[j]; c.InstanceID == it.SourceCardID {
				if c.Purpose != nil && c.Purpose.SearchesLibrary {
					n++
				}
				break
			}
		}
	}
	return n
}

// abilitySearchesLibrary reports whether stack item it, an ability,
// searches its controller's library for a land: its row (or, for a
// permanent's enters trigger, its card) declares Lands, the lands it puts
// onto the battlefield for its controller, and cast_own_stack.go's reader
// says they are searched for.
func (st *state) abilitySearchesLibrary(it *protocol.StackItemView) bool {
	if !searchesForLand(it) {
		return false
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		// A fetch land is sacrificed for its cost.
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil {
		return false
	}
	if it.Kind == "triggered" && src.Purpose != nil && src.Purpose.Lands > 0 {
		return true
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == it.Kind && r.Label == it.Label && r.Purpose != nil && r.Purpose.Lands > 0 {
			return true
		}
	}
	return false
}
