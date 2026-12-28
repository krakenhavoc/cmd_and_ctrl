package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_trick.go is Config.AttackTrickRisk (#8362 look-ahead): the
// pump a defender could cast on its blocker, priced into the attack.
//
// attackValueOf read each blocker at its printed stats, so a 3/4 swung
// into a 3/3 as "blockers can't profit" with its controller holding
// three cards and a Forest open: one Giant Growth and the bot's 3/4 is
// gone for nothing. The block side has priced the mirror since #6797
// (block_trade.go's trickRisk: a blocker that lives by one point risks
// BlockTrickShare of itself). This is the attacking twin.
//
// The window is a blocker that falls AttackTrickPump points of damage
// or fewer short of killing the attacker. A defender holding a pump
// blocks with it and pumps it +AttackTrickPump/+AttackTrickPump, so the
// block is priced again with the pumped copy (it kills the attacker and
// may now live). A defender without one blocks as printed, or not at
// all. The attack is charged the printed best block plus
// AttackTrickShare (the chance of the pump) of what the best pumped
// block adds over it, when the defender
//
//   - has a card in hand (SeatEval.Hand, a public count);
//   - has mana open (openManaOf: its untapped sources);
//   - has an open source of a pump colour (green, white, red or black)
//     that its deck can hold (mayCastColor reads its commanders'
//     colours). A seat with only Islands open, or a mono-blue commander,
//     has no pump to fear.
//
// An opened attack (cant_block.go's cantBlockGain: what removing, tapping
// or barring a blocker adds to the swing) is priced without the pump
// (state.noTrick). A pump the defender may not hold is no reason to spend
// removal in the main phase on the creature it would go on
// (judged-72a61490-1086-s1: Chaos Warp at Jolrael 1/2 to open Scrawling
// Crawler 3/2's attack, where the judge holds the removal).
//
// It ships off (#9451): 288 curated games against it, with a +2/+2 pump
// and with +1/+1, found no difference, and both leaned a few Elo the
// wrong way. `heuristic-with:AttackTrickRisk` seats it.
//
// Fair play (ADR 0247 §3): it reads the hand count, the battlefield and
// the command zone, never a card in a hand, seen or not.

// pumpColours are the colours whose decks carry instant-speed pumps.
var pumpColours = [...]string{"G", "W", "R", "B"}

// trickPumped is b pumped by Config.AttackTrickPump, when
// Config.AttackTrickRisk is on, b falls that many points or fewer short
// of killing atk, and def could hold a pump; nil otherwise.
func (p *Policy) trickPumped(st *state, atk, b *protocol.CardView, def *SeatEval) *protocol.CardView {
	n := p.cfg.AttackTrickPump
	if !p.cfg.AttackTrickRisk || p.cfg.AttackTrickShare <= 0 || n <= 0 || st.noTrick || def == nil || atk == nil || b == nil {
		return nil
	}
	need := lethalFrom(b, atk)
	dmg := p.grantDamage(b)
	if need <= 0 || dmg <= 0 || need <= dmg || need-dmg > n {
		return nil
	}
	if !st.mayHoldPump(def) {
		return nil
	}
	up := *b
	up.Power += n
	up.Toughness += n
	return &up
}

// mayHoldPump reports whether def could cast a pump now, by public
// information only: a card in hand, mana open, and an open source of a
// pump colour its deck can hold.
func (st *state) mayHoldPump(def *SeatEval) bool {
	if def.Hand <= 0 || st.openManaOf(def.ID) <= 0 {
		return false
	}
	for _, col := range pumpColours {
		if st.openSourcesOf(def.ID, col) > 0 && st.mayCastColor(def.ID, col) {
			return true
		}
	}
	return false
}
