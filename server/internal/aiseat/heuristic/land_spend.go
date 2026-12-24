package heuristic

import (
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
	return p.cfg.LandDropBySpend && p.landRaisesSpend(st, land) || p.landRaisesX(st, land)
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
	mm := p.landSpendModel(st)
	after := st.withUntappedLand(land).manaAvailable(mm)
	costs := p.spendCandidates(st, after, mm)
	if len(costs) < 2 {
		// One spell: landUnlocksSpell already answered it.
		return false
	}
	with, _ := maxSpendSet(after, costs, 0, true)
	without, _ := maxSpendSet(st.manaAvailable(mm), costs, 0, true)
	return with > without
}

// landSpendModel is the mana model of the land drop's spend search: the
// plan's, plus with Config.LandSpendRocks a land's trigger_adds mana
// (Wolfwillow Haven's extra {G}, #7050).
func (p *Policy) landSpendModel(st *state) manaModel {
	mm := p.manaModel(st)
	if p.cfg.LandSpendRocks {
		mm.triggerMana = true
	}
	return mm
}

// spendCandidates is spendCards less the spells units could not pay
// alone: the hand's and command zone's spells with ordinary printed
// costs (no X, no additional cost), cheapest first, at most
// landSpendCards of them.
func (p *Policy) spendCandidates(st *state, units []manaUnit, mm manaModel) []spendCard {
	var out []spendCard
	for _, c := range p.spendCards(st, mm) {
		if _, ok := payMana(append([]manaUnit(nil), units...), c.cost, nil); ok {
			out = append(out, c)
		}
	}
	return out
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
