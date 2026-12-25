package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_others.go is Config.TapUntapsOnOthersTurns (#8010, judged66): a
// creature that untaps in every other player's untap step is not charged
// as a lost blocker for tapping or attacking.
//
// Endbringer reads "Untap this creature during each other player's untap
// step" (CR 502.3: the untap-step permission family, with Thousand Moons
// Infantry and Seedborn Muse's permanents). Tapped on any turn, it is
// untapped before the next player's combat. In judged66's seed 6666302
// its controller was offered 145 pings, 97 "can't attack or block" and 24
// draws, and used none: at 11 life, 1v1 against two 5/6 Pyrogoyfs, each
// tap was charged about −20 as "taps blockers it needs at home"
// (tapKeepExtra), the charge for a creature tapped until the bot's own
// next untap.
//
// With the switch on, a creature the view stamps untaps_on_others_turns
// costs no block when it is tapped on the bot's own turn, or on an
// opponent's turn once that turn's blockers are declared. Before an
// opponent's blocks it still misses this combat's block. Its attack is
// charged no crack-back either (keepValue), as a vigilant attacker's.

// untapsBeforeNextBlock reports whether c, tapped now, is untapped again
// before the next block it could make.
func (p *Policy) untapsBeforeNextBlock(st *state, c *protocol.CardView) bool {
	if !p.cfg.TapUntapsOnOthersTurns || c == nil || !c.UntapsOnOthersTurns {
		return false
	}
	if st.myTurn {
		return true
	}
	switch st.step {
	case "declare_blockers", "first_strike_damage", "combat_damage", "end_combat", "postcombat_main", "end", "cleanup":
		return true
	}
	return false
}

// untappedTapMove reports whether m is an activation of the bot's own
// creature that untaps on others' turns, costing only the tap of that
// creature (no mana, no other cost), made in an end step with an empty
// stack. It spends nothing the bot keeps: the creature untaps in the next
// player's untap step, so the move clears LeftoverThreshold as ADR 0126
// §5's end step before the bot's turn would let it (#8010).
func (p *Policy) untappedTapMove(st *state, m legal.Move) bool {
	if !p.cfg.TapUntapsOnOthersTurns || st.step != "end" || len(st.view.Stack.Cards) > 0 || len(st.view.StackItems) > 0 ||
		m.Kind != legal.KindActivate || paramsSet(m.Params, nonManaActivateKeys) {
		return false
	}
	if c := m.Cost; c != nil && (c.Mana != "" || c.Life > 0 || c.Loyalty != 0 || c.Hand > 0 || c.Energy > 0 || len(c.Counters) > 0) {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || !row.TapCost || row.SacrificeSelf || row.ManaCost != "" || !rowCostsOnlyManaAndTaps(row) {
		return false
	}
	return p.untapsBeforeNextBlock(st, src)
}
