package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_spend.go prices a land drop by the castable plays it leaves this
// turn (#6765, Config.LandDropBySpend). landUnlocksSpell asks one spell
// at a time whether the land makes it payable, so two cases read as
// "this turn's mana buys nothing":
//
//   - A spell already castable without the land, whose cast leaves too
//     little for a second one: at 5 life with Quartzwood Crasher and two
//     three-drops in hand, the untapped Forest pays for all three and
//     Temple of Triumph for only the Crasher (#3615 round 10,
//     judged-6192784d-2204-s3).
//   - One untapped land that unlocks a spell beside another that does
//     not: idleTapland asked only whether some untapped land was idle,
//     so the Forest that cast nothing made Wooded Ridgeline "free" while
//     the Mountain beside it cast Grumgully (judged-dc1b6652-409-s0).
//
// A fetch that puts its land onto the battlefield tapped (Terramorphic
// Expanse) also counts as the slow alternative an unlocking land is
// played over, as a tapland does: on turn 2 the Swamp casts Mind Stone
// and Terramorphic leaves one mana (judged-a50cd815-217-s3).

// landSpendCards caps how many hand cards the spend search packs:
// 2^n subsets, and a hand past it is ample anyway.
const landSpendCards = 10

// landBuysPlay reports that playing land untapped makes this turn's
// castable plays bigger: a spell or the commander it alone makes
// payable, or, with Config.LandDropBySpend, more total mana value
// castable together from hand and command zone.
func (p *Policy) landBuysPlay(st *state, land *protocol.CardView) bool {
	if p.landUnlocksSpell(st, land) || p.landUnlocksCommander(st, land) {
		return true
	}
	return p.cfg.LandDropBySpend && p.landRaisesSpend(st, land)
}

// landRaisesSpend reports that more mana value is castable together
// this turn with land untapped than without it.
func (p *Policy) landRaisesSpend(st *state, land *protocol.CardView) (more bool) {
	if v, ok := st.landSpend[land.InstanceID]; ok {
		return v
	}
	if st.landSpend == nil {
		st.landSpend = map[string]bool{}
	}
	defer func() { st.landSpend[land.InstanceID] = more }()
	if st.seat == nil {
		return false
	}
	mm := p.manaModel(st)
	after := st.withUntappedLand(land).manaAvailable(mm)
	costs := st.spendCandidates(after, p.cfg.LandSpellNeedsTarget)
	if len(costs) < 2 {
		// One spell: landUnlocksSpell already answered it.
		return false
	}
	return maxSpend(after, costs) > maxSpend(st.manaAvailable(mm), costs)
}

// spendCandidates is the hand's and command zone's spells with ordinary
// printed costs (no X, no additional cost) that units could pay alone,
// cheapest first, at most landSpendCards of them. With needsTarget, a
// spell with no legal target now is left out (#6625).
func (st *state) spendCandidates(units []manaUnit, needsTarget bool) []manaCost {
	var out []manaCost
	add := func(card *protocol.CardView, zone string, tax int) {
		if isLand(card) || card.ManaCost == "" || card.AdditionalCost != nil || strings.Contains(card.ManaCost, "{X}") {
			return
		}
		if needsTarget && handCardHasNoTarget(card) {
			return
		}
		cost := parseManaCost(card.ManaCost, 0)
		cost.generic += tax
		cost.admits = st.castAdmits(card, zone, card.ActiveFace, 0)
		if cost.total() == 0 {
			return
		}
		if _, ok := payMana(append([]manaUnit(nil), units...), cost, nil); ok {
			out = append(out, cost)
		}
	}
	for i := range st.seat.Hand.Cards {
		add(&st.seat.Hand.Cards[i], "hand", 0)
	}
	for i := range st.seat.Command.Cards {
		card := &st.seat.Command.Cards[i]
		add(card, "command", 2*st.seat.CommanderCasts[card.InstanceID])
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].total() < out[j-1].total(); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > landSpendCards {
		out = out[:landSpendCards]
	}
	return out
}

// maxSpend is the most total mana value among costs that units pay
// together, each paid in turn out of what the ones before it left.
func maxSpend(units []manaUnit, costs []manaCost) int {
	best := 0
	for mask := 1; mask < 1<<len(costs); mask++ {
		sum := 0
		for i := range costs {
			if mask&(1<<i) != 0 {
				sum += costs[i].total()
			}
		}
		if sum <= best || sum > len(units) {
			continue
		}
		left := append([]manaUnit(nil), units...)
		ok := true
		for i := range costs {
			if mask&(1<<i) == 0 {
				continue
			}
			if left, ok = payMana(left, costs[i], nil); !ok {
				break
			}
		}
		if ok {
			best = sum
		}
	}
	return best
}

// slowLandOnOffer reports that a land drop other than m gives no mana
// this turn: a tapland, or with Config.LandDropBySpend a fetch whose
// land enters tapped. A shockland is not one: it can enter untapped.
func (p *Policy) slowLandOnOffer(st *state, m legal.Move) bool {
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](other.Params).InstanceID)
		if alt == nil {
			continue
		}
		if p.landEntry(st, alt) == "tapped" {
			return true
		}
		if p.cfg.LandDropBySpend && p.landEntry(st, alt) != "pay_life" && p.landGivesNoManaNow(st, alt) {
			return true
		}
	}
	return false
}
