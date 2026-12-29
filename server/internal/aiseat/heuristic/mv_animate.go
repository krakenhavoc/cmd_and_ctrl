package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mv_animate.go is judged32's Config.PriceManaValueAnimate: the pick of
// an ability of the bot's own that makes "target noncreature artifact
// [become] an artifact creature with power and toughness each equal to
// its mana value" (Karn, the Great Creator's +1, Xenic Poltergeist) is
// priced by what the change does, not as removal.
//
// Such a row declares no purpose, so targetsValue priced an opponent's
// artifact as answered, scaled by its worth: Karn's +1 went at an
// opponent's Sol Ring (+2.22) over the Everflowing Chalice and
// Silverbluff Bridge it kills as 0/0 creatures (+1.70)
// (judged-00355b0a-1595-s0), and at an opponent's Arcane Signet over no
// target (judged-c081e0eb-886-s0). The change kills only a pick of mana
// value 0, a 0/0 the state-based actions put into the graveyard
// (CR 704.5f), indestructible or not. Any other pick of an opponent's
// becomes their creature until the bot's next turn, a body that can
// attack or block, so it is priced below no pick at all.
//
// A pick of the bot's own artifact keeps the ordinary price.

// manaValueAnimateGift is what an opponent's artifact made a creature of
// mana value 1 or more costs the bot: a little, the body it hands them.
const manaValueAnimateGift = 0.1

// manaValueAnimateLabel reports whether an ability label makes its
// target a creature with power and toughness equal to its mana value.
func manaValueAnimateLabel(label string) bool {
	l := strings.ToLower(label)
	return strings.Contains(l, "target noncreature artifact") &&
		strings.Contains(l, "power and toughness each equal to its mana value")
}

// splitManaValueAnimatePicks keeps the picks the change kills (an
// opponent's noncreature artifact of mana value 0) and the bot's own
// picks at the ordinary price, and drops every other opponent's pick
// for manaValueAnimateGift each.
//
// With sparesOwn (#7583, mv_animate_own.go) the bot's own pick of mana
// value 0 is dropped too, for manaValueAnimateOwnLoss.
//
// With tappedOwn (#8037, mv_animate_tapped.go) the bot's own tapped pick
// is dropped too, for manaValueAnimateGift, and so is its attached
// Equipment (#10153, mv_animate_equipment.go).
func (st *state) splitManaValueAnimatePicks(targets []targetRef, sparesOwn, tappedOwn bool) (rest []targetRef, v float64) {
	for _, t := range targets {
		if sparesOwn && st.killsOwnManaValueZero(t) {
			v -= manaValueAnimateOwnLoss
			continue
		}
		// #10153 (mv_animate_equipment.go): and its attached Equipment.
		if tappedOwn && (st.animatesOwnTapped(t) || st.animatesOwnAttached(t)) {
			v -= manaValueAnimateGift
			continue
		}
		c := st.bf[t.ID]
		// #10039 (mv_animate_team.go): the teammate's is the bot's own.
		if t.Kind == "player" || c == nil || st.animateOwnSide(c) || isCreature(c) {
			rest = append(rest, t)
			continue
		}
		if manaValueOnBattlefield(c) == 0 {
			rest = append(rest, t)
			continue
		}
		v -= manaValueAnimateGift
	}
	return rest, v
}

// manaValueOnBattlefield is a permanent's mana value: its printed cost,
// X counted as 0 (CR 202.3e), and 0 for a token or a land with none.
func manaValueOnBattlefield(c *protocol.CardView) int {
	return manaValue(c.ManaCost, 0)
}
