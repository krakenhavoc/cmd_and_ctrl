package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// duel_dork_kill.go is #8055's Config.DuelOpeningDorkKill: in a duel's
// opening, an opposing mana creature is worth removing for the mana it
// adds, not only for its body.
//
// In data80's 40 Standard games (standard-goblin-rush against
// standard-overgrowth, 20 life) Goblin Rush had a Burst Lightning in hand
// or a Fanatical Firebrand on the table on turns 1–3 beside Overgrowth's
// Llanowar Elves in 14 games, killed the Elves in none, and lost 12. The
// pick was priced by the Elves' 1/1 body: Burst at +0.37, under
// InstantThreshold, and Firebrand's sacrifice ping at −0.91, below its own
// body. The Elves then paid for a turn-two three-drop (seed 8080002:
// Beast-Kin Ranger, then Elfsworn Giant and Ghalta, dead on turn 6).
//
// So with one opponent left, while that opponent has at most
// duelOpeningSources mana sources, a creature of theirs that makes
// repeatable mana adds its mana's price (killedManaValue, #6763's
// Weights.ManaSource and ManaPerExtra) times duelOpeningManaFactor to its
// removal price: a land drop the opponent loses at the point in the game
// a land drop is a turn. Instant removal at such a pick is not held for
// the end step before the bot's turn (hold_removal.go, #6596): by then the
// creature has tapped for the turn it was cast to give.
//
// #6763 kept the mana price to a fight's pick because, on damage spells,
// a turn-two Arc Trail at a summoning-sick Ornithopter of Paradise outbid
// a Talisman at a four-seat table (judged-f97c3990-282-s1, "ramp beats
// early burn"). That is still so: four-seat tables, where each opponent is
// a smaller share of the game, and a developed board are priced as before.

// duelOpeningSources is the most mana sources an opponent controls while
// its mana creature counts as opening tempo: two lands and the creature.
const duelOpeningSources = 3

// duelOpeningManaFactor scales a duel opening mana creature's mana price
// to what removing it is worth: about the heuristic's own first play
// (Firebrand's sacrifice, Burst Lightning's card), so a ping or a burn
// spell that kills a Llanowar Elves clears InstantThreshold.
const duelOpeningManaFactor = 2.6

// duelOpeningDorkTempo is the tempo bonus for removing c, a creature on
// the battlefield, or 0.
func (st *state) duelOpeningDorkTempo(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DuelOpeningDorkKill || c == nil || len(st.opps) != 1 || st.opps[0] == nil || c.Controller != st.opps[0].ID || !isCreature(c) || isLand(c) {
		return 0
	}
	mana := st.w.killedManaValue(c)
	if mana <= 0 {
		return 0
	}
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == c.Controller && repeatableMana(b) > 0 {
			n++
		}
	}
	if n > duelOpeningSources {
		return 0
	}
	return mana * duelOpeningManaFactor
}
