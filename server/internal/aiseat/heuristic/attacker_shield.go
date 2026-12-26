package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attacker_shield.go is #7627's Config.StripAttackerShield: while an
// opposing creature with hexproof or shroud attacks the bot, the Equipment
// that gives it that is worth more to a trigger's pick than the others on
// it, if the bot still holds an instant-speed play to follow with.
//
// In judged-bdabb941-2506-s1 Hullbreaker Horror's trigger could bounce any
// of the four Equipment on Aurelia, a 9/8 attacking the bot. They tied at
// their mana's price and the first listed went, Sword of Hearth and Home;
// Mask of Avacyn went back last, too late for the Horror's next trigger to
// take Aurelia out of the attack. The bot had three lands open and Shimmer
// Myr, with flash, in hand.
//
// commander_clock.go prices the same shield on a commander two or three
// hits from killing the bot, with the same share of its host.

// attackerShieldPick adds the shield's share to a pick that strips it.
func (p *Policy) attackerShieldPick(st *state, ch *protocol.PendingChoiceView, picks []*protocol.CardView, v float64, why string) (float64, string) {
	if !p.cfg.StripAttackerShield || ch.PickTarget.Beneficial || st.myTurn || st.step != "declare_attackers" || !st.holdsInstantPlay() {
		return v, why
	}
	for _, c := range picks {
		if c.Controller == st.me || c.AttachedTo == nil || !isEquipment(c) || !grantsUntargetable(c) {
			continue
		}
		host := st.bf[c.AttachedTo.ID]
		if host == nil || host.Controller == st.me || !st.atUs(host.AttackingTarget) || st.commanderClock(p.cfg, host) > 0 {
			continue
		}
		v += clockShieldShare * st.permanentValue(host)
		why = "pick target: strip the attacker's shield first"
	}
	return v, why
}

// holdsInstantPlay reports whether the bot's untapped mana pays for a card
// in its hand it can cast now, on another player's turn.
func (st *state) holdsInstantPlay() bool {
	if st.seat == nil {
		return false
	}
	mana := st.openManaOf(st.me) + protocol.ManaPoolTotal(st.seat.ManaPool)
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if !isLand(c) && instantSpeed(c) && c.CantCast == "" && manaValue(c.ManaCost, 0) <= mana {
			return true
		}
	}
	return false
}
