package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_steal.go is #7782's Config.StealOwnDeclined: a spell that declares
// Steals (#7022) and no other answer does nothing when every permanent it
// takes is already the bot's.
//
// In the data64 round (seed 7964006, turn 4) the bot cast Connive ("gain
// control of target creature with power 2 or less") at its own commander,
// Mirko, the only creature on the table with power 2 or less, at +4.60
// and over three creature casts. own_removal.go (#6566) reads a pick of
// the bot's own permanent as a pump unless the spell declares
// AnswerRemove, so the steal was priced like an Aura on its own creature.
//
// A steal that also declares an answer is left alone: Dominate and
// Jabari's Influence declare AnswerRemove, which own_removal.go already
// charges at the bot's own pick, and Grip of Phyresis still makes a Germ
// and attaches the Equipment it takes.
//
// #10091: with Config.TeamAware a teammate's permanent counts as the
// bot's own here (st.ally). In the data162 round (seed 16210006, turn 5)
// the bot cast Connive at its Two-Headed Giant teammate's Den Protector
// at +1.60, while the same steal at its own Mirko was declined: the team
// shares one life and plays as one (CR 810.4, 810.9), so the steal only
// moves a creature between teammates. st.mates is nil without TeamAware
// and at a free-for-all table, where nothing changes.

// stealsOnlyOwn reports whether card is a steal with no other declared
// answer whose every target is a permanent the bot or its teammate
// controls.
func (p *Policy) stealsOnlyOwn(st *state, card *protocol.CardView, targets []targetRef) bool {
	if !p.cfg.StealOwnDeclined || card == nil || card.Purpose == nil || !card.Purpose.Steals || (card.Purpose.Answers != nil && len(*card.Purpose.Answers) > 0) || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		if t.Kind == "player" {
			return false
		}
		if c := st.bf[t.ID]; c == nil || !st.ally(c.Controller) {
			return false
		}
	}
	return true
}

// stealRowOnlyOwn is #8570's Config.StealRowOwnDeclined: the activated-row
// half of stealsOnlyOwn. An activated row can't declare Steals, so a row
// whose label is a lasting steal (stealLabel, owner_leaves.go) is read by
// its label. In the data117 round (seed 11710402, rounds 7 to 11) the bot
// tapped five Vampires for Captivating Vampire's "gain control of target
// creature" at its own Edgar Markov and Qarsi Revenant 13 times, each
// priced at the flat activation (+0.60 to +3.90): taking what it already
// controls changes nothing but the five creatures it taps.
func (p *Policy) stealRowOnlyOwn(st *state, row *protocol.ActivatedAbilityView, targets []targetRef) bool {
	if !p.cfg.StealRowOwnDeclined || row == nil || !stealLabel(row.Label) || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		if t.Kind == "player" {
			return false
		}
		if c := st.bf[t.ID]; c == nil || !st.ally(c.Controller) {
			return false
		}
	}
	return true
}

// alliedStealPick is the price of a steal trigger's pick that takes only
// what the bot's team already controls: below "choose no target" and
// below any steal from an opponent.
const alliedStealPick = -1.0

// stealPickOnlyAllied is #10091's trigger half, on Config.StealOwnDeclined:
// a lasting steal trigger's pick (triggerSteals) whose every target is the
// bot's or its teammate's permanent. In the data162 round (seed 16210203,
// turn 6) a kicked Thieving Skydiver took its Two-Headed Giant teammate's
// Arcane Signet at +0.40, tied with the opponent's Sword of the Animist
// and ahead of it in move order. An Equipment pick is left alone: the
// Skydiver attaches the Equipment it takes, which is worth something even
// from the team's own side.
func (p *Policy) stealPickOnlyAllied(st *state, targets []targetRef) bool {
	if !p.cfg.StealOwnDeclined || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		if t.Kind == "player" {
			return false
		}
		if c := st.bf[t.ID]; c == nil || !st.ally(c.Controller) || isEquipment(c) {
			return false
		}
	}
	return true
}
