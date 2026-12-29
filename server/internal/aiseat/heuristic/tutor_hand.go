package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_hand.go is Config.TutorPicksByHand (#8068): a tutor that puts the
// card it finds into the bot's hand or on top of its library prices each
// candidate as a card in hand, much as #7147's look into hand does.
//
// A search_library pick was priced by searchValue, which is cardValue, a
// card's worth as a board piece. #7147's Config.LibraryPicksByHand prices
// a card taken into hand by libraryPickValue (distance to castable; a land
// or a rock once the hand holds the next drops), but only for a look whose
// reason says "into your hand", and a tutor's reason ("Demonic Tutor —
// search your library for a card") does not. So bot85's games saw:
//
//   - Personal and Mystical Tutor take a seven-mana Kindred Dominance on
//     turns 1 and 2, on one mana source with one land in hand (seeds
//     8501000, 8502003 and 8503000): 2.53 against Diabolic Tutor's 1.45.
//   - Demonic Tutor take Myr Battlesphere on three sources with no land
//     in hand (seed 8500100, turn 2): 4.30 against City of Brass's 1.98.
//   - Vampiric Tutor take Overgrown Tomb with three lands in hand (seed
//     8503001, turn 2), tied with two spells and won on order.
//
// The destination is read off the source: the resolving spell on the stack
// declares Tutors (to hand or the top of the library) and puts none onto
// the battlefield. A transmuted card is in the graveyard by then and shows
// no rows, so a reason that says "to your hand" (or "into your hand") counts
// too. A pick whose candidates are all lands (Expedition Map, Sylvan
// Scrying) keeps the search pricing: its colour, entry and landfall reads
// are what tell those lands apart.
//
// #8411 (Config.TutorPicksReadSearchDest): a permanent's own trigger or
// activation has no stack card that declares Tutors, and its reason says
// "revealed, to hand" (Goblin Matron, Stoneforge Mystic) or names no
// destination (Imperial Recruiter, Trophy Mage). Its pick was priced as a
// board piece, which cuts a card more than a mana short by one flat step
// and counts no land in hand. So Matron on three lands took a six-drop
// over a castable Rabblemaster, and Imperial Recruiter with two lands in
// hand took Goblin Instigator over Siege-Gang Commander. The prompt's
// search_dest (#7184) says where the card goes whatever the source: hand,
// or one card on top of the library.

// tutorPicksByHand reports whether search ch is a tutor to hand or top
// whose candidates Config.TutorPicksByHand prices as cards in hand.
func (st *state) tutorPicksByHand(cfg Config, ch *protocol.PendingChoiceView) bool {
	if !cfg.TutorPicksByHand || !cfg.LibraryPicksByHand || ch == nil {
		return false
	}
	spell := false
	for i := range ch.Options {
		if !isLand(&ch.Options[i]) {
			spell = true
			break
		}
	}
	if !spell {
		return false
	}
	// #8411: the prompt says where the card goes, whatever asked for it.
	if cfg.TutorPicksReadSearchDest && searchToHandOrTop(ch) {
		return true
	}
	if src := st.stack[ch.Source]; src != nil && src.Purpose != nil {
		return src.Purpose.Tutors > 0 && src.Purpose.TutorsOntoBattlefield == 0
	}
	r := strings.ToLower(ch.Reason)
	return strings.Contains(r, "to your hand")
}

// searchToHandOrTop reports whether search ch puts what it takes into the
// bot's hand, or one card onto the top of its library (Vampiric Tutor's
// "then shuffle and put that card on top"), by its search_dest (#7184). A
// pile of several cards for the library (Gifts Ungiven, Intuition) is
// split by an opponent, not drawn, so it is left out.
func searchToHandOrTop(ch *protocol.PendingChoiceView) bool {
	switch ch.SearchDest {
	case "hand":
		return true
	case "library":
		return ch.SearchMax == 1
	}
	return false
}

// tutorPickBase is what c, taken by a tutor into hand or onto the top of
// the library, is worth before the board is read. A land, and a rock once
// the hand holds the next drops, are priced as libraryPickValue prices
// them. A spell keeps its distance discount for each mana it is short
// (nonlandKeepValue, as a card kept in hand is priced), where
// libraryPickValue cuts a look's card only once: a look offers a few cards
// it did not choose, while a tutor names one card out of the whole library,
// and a card it can't cast for four turns is a tutor spent on nothing now.
// An instant it can cast is worth at least a card, as in libraryPickValue.
func (st *state) tutorPickBase(cfg Config, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	sources := st.manaSources()
	if isLand(c) {
		// #9126 (tutor_land_unlock.go): and what it unlocks in hand.
		return max(st.libraryPickValue(cfg, c), st.tutoredLandUnlock(cfg, c, sources))
	}
	if isPureRock(c) && st.rampSpare(cfg, sources) {
		return st.libraryPickValue(cfg, c)
	}
	v := st.nonlandKeepValue(cfg, c)
	if isType(c, "instant") && st.manaShort(cfg, c, sources, "") == 0 {
		v = max(v, st.w.Hand)
	}
	return v
}

// tutorHandValue is Config.TutorPicksByHand's price of taking c: the look
// into hand's (valueTakenFromLibrary's LibraryPicksByHand branch) from
// tutorPickBase, with answers the count of answers already priced in this
// pick.
func (st *state) tutorHandValue(cfg Config, ch *protocol.PendingChoiceView, c *protocol.CardView, answers *int) float64 {
	base := st.tutorPickBase(cfg, c)
	if a := st.answerPickValue(cfg, ch, c, *answers); a > 0 {
		*answers++
		base = max(base, a)
	}
	v := max(st.tutorBoardValue(cfg, c, base, true), st.lookAnswerValue(cfg, c))
	// #9142 (tutor_lethal_answer.go): an answer that keeps the bot alive.
	if l := st.tutorLethalAnswerValue(cfg, ch, c); l > 0 {
		v = max(v, base+l)
	}
	// #8471 (tutor_chain.go): a tutor is worth less than what it finds.
	if limit, ok := st.tutorChainCap(cfg, ch, c); ok {
		v = min(v, limit)
	}
	return v
}
