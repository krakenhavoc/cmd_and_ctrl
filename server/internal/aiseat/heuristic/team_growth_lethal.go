package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_growth_lethal.go is Config.CommanderReadsTeamGrowth: an opposing
// commander's next hit counts the team growth its controller's own
// activated rows can pay for on that seat's next turn.
//
// commanderLethalNext (removal_threat.go) asked whether an opposing
// commander's printed combat power, added to the commander damage it has
// already dealt the bot, reaches the limit. A commander whose seat grows
// its whole team with mana it will have next turn was read at its
// current size. In 7605006 (otc-most-wanted at a four-precon table,
// #7546) Olivia, Opulent Outlaw had dealt heuristic0 10 commander
// damage as a 7/7 flier. Its seat held five Treasures beside its lands,
// and on its turn three activations of "{3}, Sacrifice two Treasures:
// two +1/+1 counters on each creature you control" made her a 13/13: the
// 21st point, from 22 life. The read saw 10 + 7 < 21, so #2679's cap
// priced removing her at her tax, below a Kellogg (7.68 against 3.48 two
// turns earlier) and below a 7/6 Shapeshifter for the last -1/-1 counter.
// The bot reads its own activated pumps in the kill check (#7058,
// activated_pumps_kill.go); this reads the opponent's the same way, for
// the one question of whether its commander's next hit is lethal.
//
// With the switch, the commander's power for that question adds the
// best of its controller's repeatable activated growth rows that reach
// it: a declared TeamCounters (+N counters on each creature, narrowed by
// TeamSubtype) or a TeamPump's power (narrowed by TeamPumpSubtype,
// TeamPumpExceptSubtype and TeamPumpMinPower; a per-creature pump is left
// out), times how many times the seat's mana sources pay the row's mana
// cost on its next turn. Every mana source counts, tapped or not, since
// it untaps first. A row that taps or sacrifices its source counts once;
// a row with X, or no mana in its cost, is left out. Other costs (Olivia's
// two Treasures) are not read off the wire, so the count errs toward
// lethal, as crackBackPower does.

// teamGrowthFor is how much power opposing creature c's controller can
// add to it with its own activated growth rows on its next turn.
func (st *state) teamGrowthFor(c *protocol.CardView) int {
	sources := 0
	for i := range st.view.Battlefield.Cards {
		x := &st.view.Battlefield.Cards[i]
		if x.Controller == c.Controller && (isLand(x) || len(x.ManaAbilities) > 0) {
			sources++
		}
	}
	if sources == 0 {
		return 0
	}
	best := 0
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != c.Controller {
			continue
		}
		for j := range src.ActivatedAbilities {
			ab := &src.ActivatedAbilities[j]
			per := teamGrowthPer(ab.Purpose, c)
			if per <= 0 || ab.ManaCost == "" || strings.Contains(ab.ManaCost, "X") {
				continue
			}
			mv := parseManaCost(ab.ManaCost, 0).total()
			if mv <= 0 {
				continue
			}
			n := sources / mv
			if ab.TapCost || ab.SacrificeSelf {
				n = min(n, 1)
			}
			best = max(best, n*per)
		}
	}
	return best
}

// teamGrowthPer is the power one activation of a row declaring pp adds to
// creature c, or 0.
func teamGrowthPer(pp *protocol.PurposeView, c *protocol.CardView) int {
	if pp == nil {
		return 0
	}
	if pp.TeamCounters > 0 && (pp.TeamSubtype == "" || hasSubtypeWord(c, strings.ToLower(pp.TeamSubtype))) {
		return pp.TeamCounters
	}
	tp := pp.TeamPump
	if tp == nil || tp.Power <= 0 || pp.TeamPumpPerCreature {
		return 0
	}
	if pp.TeamPumpSubtype != "" && !hasSubtypeWord(c, strings.ToLower(pp.TeamPumpSubtype)) {
		return 0
	}
	if pp.TeamPumpExceptSubtype != "" && hasSubtypeWord(c, strings.ToLower(pp.TeamPumpExceptSubtype)) {
		return 0
	}
	if pp.TeamPumpMinPower > 0 && combatPower(c) < pp.TeamPumpMinPower {
		return 0
	}
	return tp.Power
}
