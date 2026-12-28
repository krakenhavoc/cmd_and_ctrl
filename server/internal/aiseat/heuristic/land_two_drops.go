package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_two_drops.go is Config.TaplandCountsDropsLeft (#9461). idleTapland
// asks of each untapped land on offer whether it alone buys a play this
// turn. With an extra land drop (Uro's escape, Exploration, Azusa, Oracle
// of Mul Daya) two of them can be played, and a pair can buy a cast that
// neither buys alone. In seed 8700001 (seat 2, turn 10) Forest and
// Mana Confluence were untapped beside Oracle of Mul Daya {3}{G}: Island
// and Command Tower together cast it, each alone did not, so Temple of
// Mystery went down as idle, then Command Tower, and the Oracle waited.

// twoDropsCap bounds the untapped lands paired.
const twoDropsCap = 6

// untappedPairBuysMore reports that, with two or more land drops left,
// two of the untapped lands on offer other than m's, played together,
// let more mana value be cast this turn than any one of them alone (the
// tapland beside it adds nothing this turn).
func (p *Policy) untappedPairBuysMore(st *state, m legal.Move) bool {
	if !p.cfg.TaplandCountsDropsLeft || st.seat == nil || st.landDropsLeft() < 2 {
		return false
	}
	var alts []*protocol.CardView
	seen := map[string]bool{}
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		alt := st.castSource(decode[castParams](other.Params).InstanceID)
		if alt == nil || seen[alt.InstanceID] || len(alt.ManaAbilities) == 0 || !p.landEntersUntapped(st, alt) {
			continue
		}
		seen[alt.InstanceID] = true
		alts = append(alts, alt)
		if len(alts) == twoDropsCap {
			break
		}
	}
	if len(alts) < 2 {
		return false
	}
	mm := p.landSpendModel(st)
	cards := p.spendCards(st, mm)
	if len(cards) == 0 {
		return false
	}
	one := 0
	for _, a := range alts {
		s, _ := maxSpendSet(st.withUntappedLand(a).manaAvailable(mm), cards, 0, true)
		one = max(one, s)
	}
	for i := range alts {
		first := st.withUntappedLand(alts[i])
		for j := i + 1; j < len(alts); j++ {
			if s, _ := maxSpendSet(first.withUntappedLand(alts[j]).manaAvailable(mm), cards, 0, true); s > one {
				return true
			}
		}
	}
	return false
}
