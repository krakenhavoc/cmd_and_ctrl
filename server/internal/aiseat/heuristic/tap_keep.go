package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_keep.go is Config.TapKeepsBlockers (#6791): an activation that taps
// the bot's creatures pays for the defence they leave, as an attacker
// does (crack_back.go, #6608).
//
// tapCreatureCost charged a tapped creature a flat tappedBlocker, plus
// its attack in the precombat main phase. At 10 life Captivating
// Vampire tapped all five of the bot's Vampires in the beginning of
// combat to steal a 2/3 (#3615 round 11, Ds-9009 seq 2223): the attack
// they would have made was not charged (the step was not the main
// phase), and five blockers cost 1.5 against an opponent with ten power
// on the board. The bot took 8 on the backswing.
//
// With the switch on:
//   - the beginning of combat on the bot's own turn charges a tapped
//     creature its attack as the precombat main phase does: the
//     attackers are not declared yet, so a creature tapped now does not
//     attack (CR 508.1a), as crew_attack.go already reads the step;
//   - every creature the activation taps (its own {T} source, crew,
//     waterbend, "tap N untapped creatures you control") is taken from
//     the bot's blockers together, and the crack-back's cost with them
//     gone, less its cost with them home, is the least the taps cost
//     (crackBackThreat, crackCost). What tapCreatureCost already
//     charged them (the flat blocker and the attack given up) counts
//     toward it, so a creature is charged the larger of its attack and
//     its defence, never both: had it stayed untapped it could have done
//     one or the other.
//
// A tap in the bot's end step before its own untap costs nothing, as
// tapCreatureCost has it.

// tapKeepExtra is what tapping `tapped` costs the bot's defence until its
// next untap beyond `charged`, the price already put on those taps. Zero
// with the switch off, with no opponent, before the bot's untap, and
// when none of them is a blocker at home now.
//
// skip is the opposing creatures the activation itself taps before they
// can attack this cycle (#7319, tap_stops.go): they are out of the
// crack-back with the bot's blockers home and with them gone alike.
//
// made is the creature tokens the activation itself makes (#7935,
// tapKeepTokens in tap_keep_tokens.go): they stay home beside the
// blockers that remain.
func (p *Policy) tapKeepExtra(st *state, tapped []*protocol.CardView, charged float64, skip map[string]bool, made []*protocol.CardView) float64 {
	if !p.cfg.TapKeepsBlockers || len(st.opps) == 0 || st.beforeMyUntap || len(tapped) == 0 {
		return 0
	}
	home := homeBlockers(st)
	gone := make(map[string]bool, len(tapped))
	for _, c := range tapped {
		// #8010 (Config.TapUntapsOnOthersTurns): untapped before the
		// next block (untap_others.go). #8485
		// (Config.TapSpendsDyingCreatures): or dead in this combat
		// either way (tap_dying_blocker.go).
		if p.tapLosesNoBlock(st, c) {
			continue
		}
		gone[c.InstanceID] = true
	}
	var without []*protocol.CardView
	for _, c := range home {
		if !gone[c.InstanceID] {
			without = append(without, c)
		}
	}
	if len(without) == len(home) {
		return 0
	}
	without = append(without, made...)
	// #9254: each read once for each set of blockers (tap_keep_memo.go).
	eqIn, killIn := p.crackBackKept(st, home, skip)
	eqOut, killOut := p.crackBackKept(st, without, skip)
	keep := p.crackCost(st, eqOut, killOut) - p.crackCost(st, eqIn, killIn)
	return max(keep-charged, 0)
}

// activationTaps is the bot's untapped creatures activation cp taps as
// its cost: its source when the row has {T}, and the creatures named for
// crew, waterbend and "tap untapped creatures you control". Each once.
func activationTaps(st *state, src *protocol.CardView, cp activateParams) []*protocol.CardView {
	var out []*protocol.CardView
	seen := map[string]bool{}
	add := func(c *protocol.CardView) {
		if c == nil || c.Tapped || !isCreature(c) || c.Controller != st.me || seen[c.InstanceID] {
			return
		}
		seen[c.InstanceID] = true
		out = append(out, c)
	}
	if src != nil {
		if row := activatedRow(src, cp.AbilityIndex); row != nil && row.TapCost {
			add(src)
		}
	}
	for _, ids := range [][]string{cp.CrewIDs, cp.WaterbendIDs, cp.TapIDs} {
		for _, id := range ids {
			add(st.bf[id])
		}
	}
	return out
}
