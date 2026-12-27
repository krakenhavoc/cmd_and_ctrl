package heuristic

import (
	"fmt"
	"strings"
)

// chaos_price.go is Config.PriceChaosRows (#8337): what a planar die
// roll's chaos face is worth to the bot, read off the face-up planes'
// chaos rows (protocol.AbilityRowView.Chaos, CR 311.7).
//
// CR 901.9b: the planar die has one chaos face and one planeswalk face
// in six. valueOfPlanarDie took the free roll at the flat special-action
// price under every plane, and dice_ignore.go kept a chaos as the
// roller's own gain. In bot139's 24 Planechase games the bot rolled the
// free die 13 times under Academy at Tolaria West, whose chaos discards
// its controller's hand, and 5 under Astral Arena, whose chaos deals 2
// damage to each creature.
//
// With the switch on, a chaos row is priced from what it says:
//
//   - a declared sweep (Astral Arena, Crime Scene, The Western Cloud) is
//     what sweepCostBy says it costs the bot with the planar controller
//     as its caster: negative when the bot's board loses more than its
//     opponents';
//   - a "discard your hand" (Academy at Tolaria West, the one chaos row
//     the bot can read for it; trigger rows may not declare
//     Purpose.DiscardsHand) is Weights.Hand for each card in the bot's
//     hand, when the bot is the planar controller;
//
// and every other chaos row at 0, unread, as before. The roll is worth
// one sixth of the sum. A planeswalk, what leaving the face-up plane
// gives up, is not priced: that waits on an owner decision (#8337).
//
// Read by valueOfPlanarDie (the free roll is the flat price plus that
// sixth, so it is skipped once the chaos costs more than the flat price
// less PassThreshold), rollSpareManaDie (a paid roll is taken only when
// the chaos is worth at least nothing, in place of #8328's two gates)
// and diceIgnoreValue (a chaos worth less than nothing is ignored before
// a blank or a planeswalk).
//
// Off (BaselineConfig and `heuristic-without:PriceChaosRows`) each reader
// is as before.

// chaosOdds is the planar die's chance of a chaos (CR 901.9b).
const chaosOdds = 1.0 / 6

// chaosValue is what one chaos of the face-up planes is worth to the bot,
// and whether a face-up plane has a chaos row at all.
func (st *state) chaosValue(cfg Config) (float64, bool) {
	if st.view == nil || st.view.Planechase == nil {
		return 0, false
	}
	pc := st.view.Planechase
	controller := pc.PlanarController
	if controller == "" {
		controller = st.me
	}
	v, seen := 0.0, false
	for i := range pc.FaceUp {
		for _, r := range pc.FaceUp[i].AbilityRows {
			if !r.Chaos {
				continue
			}
			seen = true
			if r.Purpose != nil && r.Purpose.Sweep != nil {
				v -= st.sweepCostBy(cfg, r.Purpose.Sweep, controller, 0)
			}
			if controller == st.me && strings.Contains(strings.ToLower(r.Label), planeDiscardsHandWords) {
				v -= st.w.Hand * float64(len(st.seatHand()))
			}
			// #8337 (chaos_edict.go): an edict on every player.
			if cfg.PriceChaosEdicts {
				v += st.chaosEdictValue(cfg, &r)
			}
		}
	}
	return v, seen
}

// chaosRollValue is valueOfPlanarDie's price for the free roll with the
// switch on: the flat price plus a sixth of the chaos.
func (p *Policy) chaosRollValue(st *state) (float64, string) {
	chaos, seen := st.chaosValue(p.cfg)
	if !seen || chaos == 0 {
		return p.cfg.SpecialActionValue, "roll the free planar die"
	}
	return p.cfg.SpecialActionValue + chaosOdds*chaos, fmt.Sprintf("roll the free planar die (chaos %+.2f)", chaos)
}

// chaosHurts reports whether, with the switch on, the face-up planes'
// chaos costs the bot something.
func (st *state) chaosHurts(cfg Config) bool {
	v, _ := st.chaosValue(cfg)
	return v < 0
}
