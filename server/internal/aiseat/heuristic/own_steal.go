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

// stealsOnlyOwn reports whether card is a steal with no other declared
// answer whose every target is a permanent the bot controls.
func (p *Policy) stealsOnlyOwn(st *state, card *protocol.CardView, targets []targetRef) bool {
	if !p.cfg.StealOwnDeclined || card == nil || card.Purpose == nil || !card.Purpose.Steals || (card.Purpose.Answers != nil && len(*card.Purpose.Answers) > 0) || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		if t.Kind == "player" {
			return false
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller != st.me {
			return false
		}
	}
	return true
}
