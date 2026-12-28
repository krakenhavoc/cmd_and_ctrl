package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// wanted_rock.go is #7872's Config.WantedRockCostsMana: a mana rock the
// bot still wants costs more to give up than a card is worth.
//
// spareManaCost (spare_mana.go) discounts a spare rock and left every
// other one at its board value, 1.00, or 0.55 once tapped for mana:
// SacrificedRockUntaps reads the untapped value only for a rock's own
// row, not for one paid to another permanent's outlet or to a spell. A
// +1/+1 counter is 1.45, so Bartolomé del Presidio ate two tapped
// Talismans on turn 3 with Edgar Markov and three more spells uncast,
// and, in another game, Fellwar Stone and then Thought Vessel on turn 4
// (docs/bot-measurements/7872-wanted-rocks.md).
//
// With the switch on, a rock that is not spare costs its untapped value
// plus RampPerMana for each mana it makes that the bot's other sources
// are short of spareManaBar, the bar that made it not spare. That is the
// premium rampPremium pays to cast the same rock, charged to give it up.
// A rock held only for a rock in hand or an instant leaves the bot short
// of nothing, and is read as before: Talisman of Hierarchy still goes to
// Spirit-Sister's Call for Sol Ring. So is one that won't untap. A rock
// that is dying anyway still costs only its share of this (sacrifice.go).

// wantedRockCost is what giving up c, which is not spare, costs: `full`,
// or for a mana rock under Config.WantedRockCostsMana its untapped value
// and the mana the bot is then short of.
func (p *Policy) wantedRockCost(st *state, c *protocol.CardView, paid []string, full float64) float64 {
	if !p.cfg.WantedRockCostsMana || !p.manaRock(st, c) || WontUntap(c) {
		return full
	}
	short := min(repeatableMana(c), p.spareManaBar(st)-st.otherMana(c, paid, p.cfg.SacrificeReadsGrantedMana))
	if short <= 0 {
		return full
	}
	return max(full, p.sacrificedRockValue(st, c)) + p.cfg.RampPerMana*float64(short)
}
