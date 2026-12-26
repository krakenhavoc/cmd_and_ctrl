package heuristic

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_lands_order.go is Config.UntapLandsOrderTapped (#8611): an
// activation of the bot's own that untaps two or more target lands
// ("+1: Untap two target lands.", Garruk Wildspeaker; Argothian Elder,
// Hope Tender) is offered, and picks, the pair of its own lands that are
// tapped now and make the most mana.
//
// data121 (round 11, Oathbreaker tables, seeds 12160400–12160605): the
// clause's candidates were ranked by boardValue, which prices an untapped
// land above a tapped one, so the capped walk and #6716's fullest set of
// the bot's own side were built from its untapped Forests first.
// In 7 of 21 Garruk activations no offer untapped two of the bot's
// tapped lands, and Decide priced every pick that nets any mana at the
// flat ActivateBase, so the bot untapped one tapped Forest beside an
// untapped one (or an opponent's), netting one mana where two were
// there. Seed 12160605, turn 11: eleven of its fourteen Forests tapped,
// it untapped one of them and an opponent's untapped Forest.
//
// Two halves, one switch:
//
//   - TargetOrder puts the bot's own tapped lands first for such a row,
//     by the mana their next tap makes (nextTapMana), then its untapped
//     lands, then an opponent's untapped lands, and an opponent's tapped
//     lands last (each is mana for that opponent). The fullest own set
//     is then the pair the row is for.
//   - untapLandPickBonus (untap_land_pick.go) reads these rows too, so
//     among the offers that net mana the one untapping more of the bot's
//     tapped mana wins the tie.

// untapLandsOrder is the order offset of a land candidate for a row that
// untaps target lands, from the best place to the worst. A land's
// nextTapMana is added inside its band, so among the bot's tapped lands
// the one whose tap makes the most comes first.
const (
	untapOwnTappedOrder   = 4e6
	untapOwnUntappedOrder = 3e6
	untapOppUntappedOrder = 2e6
	untapOppTappedOrder   = -2e6
)

// untapsTargetLands reports whether a row's label untaps the lands it
// targets: #7134's whole-text "untap N target lands" rows, or #8008's
// "untap it" / "untap target land".
func untapsTargetLands(label string) bool {
	return untapLandsLabel(label) || untapsItsTarget(label)
}

// untapsLandsSource reports whether src, a permanent the bot controls,
// has an activated row that untaps target lands. The enumerator orders a
// source's candidates without naming the row, so every land-targeting
// row of such a source gets this order; no card in the catalog has a
// second row that targets a land to harm it.
func (st *state) untapsLandsSource(src uuid.UUID, seen map[uuid.UUID]bool) bool {
	if src == uuid.Nil {
		return false
	}
	if r, ok := seen[src]; ok {
		return r
	}
	r := false
	if c := st.bf[src.String()]; c != nil && c.Controller == st.me {
		for i := range c.ActivatedAbilities {
			if untapsTargetLands(c.ActivatedAbilities[i].Label) {
				r = true
				break
			}
		}
	}
	seen[src] = r
	return r
}

// untapLandOrder is land c's place in a land-untap row's order.
func (st *state) untapLandOrder(c *protocol.CardView) float64 {
	mana := float64(nextTapMana(c))
	switch {
	case c.Controller == st.me && c.Tapped:
		return untapOwnTappedOrder + mana
	case c.Controller == st.me:
		return untapOwnUntappedOrder + mana
	case !c.Tapped:
		return untapOppUntappedOrder
	default:
		return untapOppTappedOrder - mana
	}
}
