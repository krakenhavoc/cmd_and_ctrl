package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// token_removal.go is #6568's Config.TokenRemovalShare: one-for-one
// removal aimed at a token.
//
// cardTargetValue prices an opposing permanent by its body, so a 1/1
// flying Thopter token priced 3.79 against 3.60 for Veyran, Voice of
// Duality, the opposing commander, and Mortify went at the Thopter.
// Removal is scarce in Commander, and a spell that removes one token
// trades a card for something its controller made as one of several,
// usually for a fraction of a card. So when a spell that declares it
// removes ("remove" among its answers, ADR 0142) has one pick, and that
// pick is an opposing token its clause declares nothing else for
// (plainPick), the pick keeps TokenRemovalShare of its price. A token is
// still the target when nothing else is worth more, and a big token
// (a 20/20 Marit Lage) is still worth removing. A spell with several
// picks, or a declared damage pick, is priced as before; a pick of the
// bot's own that the cast could have left out is not counted
// (own_pick_hold.go, #9467).

// tokenRemovalWaste is how much of a cast's target price its one token
// pick did not earn, for the caller to subtract. Zero with the share at
// 1 (or unset) and for a permanent spell.
func (p *Policy) tokenRemovalWaste(st *state, c *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	share := p.cfg.TokenRemovalShare
	targets = p.opposingPicks(st, c, cp, targets) // #9467
	if share <= 0 || share >= 1 || c == nil || isPermanentSpell(c) || len(targets) != 1 {
		return 0
	}
	t := targets[0]
	if t.Kind != "card" || !plainPick(entryOf(t)) || !castStatementPurpose(c, cp, t).Declares("remove") {
		return 0
	}
	bc := st.bf[t.ID]
	if bc == nil || bc.Controller == st.me || !bc.IsToken {
		return 0
	}
	return (1 - share) * st.cardTargetValue(p.cfg, t.ID)
}
