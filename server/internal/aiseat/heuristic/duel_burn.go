package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// duel_burn.go is #7186's Config.DuelFaceBurnReach: in a duel, burn that
// could hit a creature is not spent on a face the bot cannot finish.
//
// In 120 Standard 1v1 games (the two curated Standard decks, 20 life) the
// heuristic sent Burst Lightning at the opponent's face 48 times, 39 of
// them at 18–20 life, 45 on turns 1–3. The face pick was priced
// +1.20 (giftsValue's damage to an opponent), above casting the bot's own
// Fanatical Firebrand with its one Mountain (+0.92), above killing a
// Llanowar Elves (+0.97), and within HeldPickMargin of killing an opposing
// one-drop the hold for an opponent's turn kept back (+1.80). Two damage
// at 20 life buys a duel almost nothing; the card is a removal spell, and
// the mana was the bot's turn-one play. Four-seat Commander tables don't
// show it: there each opponent's life is worth a smaller share.
//
// So with one opponent left, a cast whose every pick is that opponent's
// face, of a spell that could target a creature (target_mode "any"), keeps
// none of its targets' price while that opponent is out of reach: above
// DangerLife (where targetsValue's own danger premium starts), and above
// the combined combat power of the bot's creatures once the burn's
// declared damage is dealt. Burst Lightning declares no target entry, only
// "remove", so its damage counts as none; a declared entry's damage
// counts, and a declared kill is always in reach. Out of reach the card
// stays in hand for a creature, or for the turn the opponent comes into
// reach, and the mana goes to what the bot develops. A spell that can only
// hit a player (Boltwave), a trigger's or an activation's pick, an X
// spell, and every table with two or more opponents left are priced as
// before.

// faceBurnOutOfReach reports whether a cast's picks are all the one live
// opponent's face, for the damage of a spell that could hit a creature,
// and that opponent stays out of reach (Config.DuelFaceBurnReach).
func (p *Policy) faceBurnOutOfReach(st *state, card *protocol.CardView, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) bool {
	if !p.cfg.DuelFaceBurnReach || card == nil || card.TargetMode != "any" || len(targets) == 0 || len(st.opps) != 1 {
		return false
	}
	opp := st.opps[0]
	if opp == nil || opp.CantLoseLife || opp.Life <= st.w.DangerLife {
		return false
	}
	damage := 0
	for _, t := range targets {
		if t.Kind != "player" || t.ID != opp.ID {
			return false
		}
		switch e := entryOf(t); {
		case e == nil:
			// Undeclared: only a removal spell's pick is read as burn.
			if card.Purpose == nil || !card.Purpose.Declares("remove") {
				return false
			}
		case e.Damage > 0 && !e.DamageIsX:
			damage += e.Damage
		default:
			return false
		}
	}
	return opp.Life-damage > st.myCombatPower()
}

// myCombatPower is the combat power of every creature the bot controls:
// what one swing would deal with nothing blocking.
func (st *state) myCombatPower() int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) {
			n += combatPower(c)
		}
	}
	return n
}
