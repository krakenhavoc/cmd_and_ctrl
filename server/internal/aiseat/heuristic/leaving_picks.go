package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// leaving_picks.go is #7627's Config.PickSkipsLeavingOwner: a trigger's
// target that leaves the game with its owner in this combat is worth
// nothing.
//
// owner_leaves.go (#7022) reads the bot's swing before attackers are
// declared, for a reanimation or a steal. Once they are declared the read
// is surer: in judged-0e3d04db-1640-s1 Anya, a 7/7 flier, was attacking a
// seat at 5 life with no flying blocker, and Nelly Borca's attack trigger
// suspected that seat's Satya, whose player was dead two steps later.
//
// The seat is taken as dead when the bot's attackers declared at it get at
// least its life past its best blocks. The pick keeps its price for
//
//   - a creature that could still block one of those attackers: taking it
//     out of the way is what makes the kill sure (judged-c71bfd99-1792-s0,
//     Atraxa, a lifelinker, untapped at 4 life);
//   - a Beneficial clause;
//   - a permanent the dying player controls and does not own, which goes
//     back to its owner.

// diesToDeclaredAttack reports whether seat dies to the attackers the bot
// has declared at it, blocks still to come.
func (st *state) diesToDeclaredAttack(seat string) bool {
	e := st.evals[seat]
	if !st.myTurn || st.step != "declare_attackers" || e == nil || e.Eliminated || e.CantLoseLife || e.Life <= 0 {
		return false
	}
	var attackers, blockers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c):
		case c.Controller == st.me && c.AttackingTarget == seat:
			attackers = append(attackers, c)
		case c.Controller == seat && !c.Tapped:
			blockers = append(blockers, c)
		}
	}
	return len(attackers) > 0 && unblockedPower(st, seat, attackers, blockers) >= e.Life
}

// mayStillBlock reports whether opposing creature c could block one of the
// attackers the bot has declared at its controller.
func (st *state) mayStillBlock(c *protocol.CardView) bool {
	if !isCreature(c) || c.Tapped {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == st.me && a.AttackingTarget == c.Controller && couldBlock(st, c.Controller, a, c) {
			return true
		}
	}
	return false
}

// leavingPick prices a pick whose every card leaves with its owner at
// nothing.
func (p *Policy) leavingPick(st *state, ch *protocol.PendingChoiceView, picks []*protocol.CardView, v float64, why string) (float64, string) {
	if !p.cfg.PickSkipsLeavingOwner || v <= 0 || ch.PickTarget.Beneficial {
		return v, why
	}
	for _, c := range picks {
		if c.Controller == st.me || c.Controller != c.Owner || st.mayStillBlock(c) || !st.diesToDeclaredAttack(c.Owner) {
			return v, why
		}
	}
	return 0, "pick target: it leaves with its owner this combat"
}
