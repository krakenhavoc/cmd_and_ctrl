package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// commander_away.go is Config.CommanderCapCountsTax (#9512): removal of an
// opposing commander whose next cast its owner can't afford next turn
// counts the turns it stays in the command zone.
//
// net_removal.go caps a spell's removal of an opposing commander at
// 2 × CommanderTax and ONE turn of it (DamageToOpponent × power and a turn
// of its engine), because it comes back. That turn is right while the owner
// can recast it on their next turn. The next cast costs its mana value plus
// {2} for each earlier cast from the command zone (CR 903.8), and the cap
// read neither. Seed 26500021, turn 5: Fateful Absence went at Tatyova, a
// 3/3 cast once and back next turn, over Y'shtola, cast twice, whose next
// cast is eight mana beside her owner's five lands; the cap priced both at
// their tax and a turn. The other places that price a commander's loss
// (edict_aim.go, race_trade.go, outlet_commander.go, counter_commander.go)
// already count the casts made.
//
// With the switch on, such a move adds one more turn of the commander for
// each mana its next cast is beyond the owner's mana next turn (the mana
// its permanents make, less the commander's own, plus one land drop), at
// most commanderAwayTurns. It is priced on the removal's scale
// (RemovalConfidence × leaderBoost, as the cap is) and never lifts the
// pick above its uncapped price: what removing a commander for good is
// worth is what removing any other permanent is. A commander the owner can
// recast next turn is left as it was, and so are one cast fewer than
// commanderAwayCasts times, one another seat has stolen, one attacking or
// blocking (the combat prices it), one in a target prompt of the bot's own
// (pickedCommanderValue prices the recast there), and a spell that
// declares a bounce: its owner may keep it in hand and cast it again for
// its mana value, untaxed (CR 903.9b). A modal spell is left out too: its
// card purpose is not its chosen mode's.
// Exile and destroy are alike here: from the graveyard or exile its owner
// may put it into the command zone (CR 903.9a).

// commanderAwayTurns is the most extra turns a commander's away time is
// counted for: past that the board, not the tax, decides.
const commanderAwayTurns = 2

// commanderAwayCasts is the fewest casts from the command zone that make a
// commander's tax its owner's problem. A commander cast once is dear to
// recast only because it is early, and its owner's mana catches up within
// a turn or two: that is #6719's reason a spell keeps the cap
// (judged-152bdc18-352-s2), and with one cast counted the bot cast Damn
// at Nelly Borca over Toxic Deluge for five, and Generous Gift at Aurelia
// over holding it for Hydroid Krasis.
const commanderAwayCasts = 2

// commanderExtraTurns is how many turns past the next one commander c's
// owner can't cast it again, at most commanderAwayTurns.
func (st *state) commanderExtraTurns(c *protocol.CardView) int {
	casts := st.commanderCastsOf(c)
	if casts < commanderAwayCasts {
		return 0
	}
	next := manaValue(c.ManaCost, 0) + 2*casts
	mana := st.manaSourcesOf(c.Owner) - repeatableMana(c) + 1
	return min(max(next-mana, 0), commanderAwayTurns)
}

// commanderAwayValue is what the move's removal of opposing commanders
// gains for the turns they stay away beyond the one #2679's cap counts.
// self is the card cast; zero with the switch off.
func (p *Policy) commanderAwayValue(st *state, targets []targetRef, self *protocol.CardView) float64 {
	if !p.cfg.CommanderCapCountsTax || !p.cfg.NetRemoval || self == nil || self.Purpose == nil ||
		!self.Purpose.Declares("remove") || self.Purpose.RemovesByBounce || self.Modes != nil ||
		st.answersOwnRemovalPrompt() {
		return 0
	}
	var v float64
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || !c.IsCommander || c.Controller == st.me || c.Owner != c.Controller || st.mate(c.Controller) ||
			c.AttackingTarget != "" || c.BlockingTarget != "" {
			// A commander in combat is priced by the combat's own terms
			// (combat_doom.go, attacker_save.go): a blocker the block
			// kills anyway stays away no longer for the removal.
			continue
		}
		extra := st.commanderExtraTurns(c)
		if extra == 0 {
			continue
		}
		capped := st.cardTargetValue(p.cfg, c.InstanceID)
		open := p.cfg
		open.NetRemoval = false
		room := st.cardTargetValue(open, c.InstanceID) - capped
		if room <= 0 {
			continue
		}
		turn := p.cfg.DamageToOpponent*float64(max(c.Power, 0)) + st.commanderEngineTurn(p.cfg, c)
		v += min(room, float64(extra)*turn*p.cfg.RemovalConfidence*st.removalBoost(p.cfg, c))
	}
	return v
}
