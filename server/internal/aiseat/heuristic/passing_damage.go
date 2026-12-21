package heuristic

import (
	"math"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// passing_damage.go is Config.KeepAnswerForPassing (#6924): an answer in
// hand that can remove a permanent the bot holds whose control passes on
// at the next upkeep (ControlPassesEachUpkeep: Alexios, Deimos of
// Kosmos) is kept for it, at the damage it will deal the bot.
//
// PricePassingControl (passing_control.go) prices removing such a
// permanent as removing the opponent's threat it becomes, and
// SweepPassingControl keeps the wipe that kills it. A single-target
// answer was still read by its mana value alone when the bot chose what
// to keep: in #3615's round 13 lost games the bot held Alexios and
// Deadly Rollick (E 13028 sw R6), and the answer's keep price did not
// know that Alexios, a turn later, would be an opponent's hasty trampler
// that must attack.
//
// passingDamage is that damage: for each live opponent in turn order
// after the bot (one turn each, the round the permanent goes round), its
// combat power shared among the players that opponent's attack can go
// at (the other live players, less any its attack restrictions name).
// Its price is the life it costs the bot from where it stands
// (Weights.LifeCostValue). An answer in hand whose legal targets include
// the permanent keeps at least that price, or the removal price of it as
// the opponent's threat it becomes (cardTargetValue, as #6951 prices the
// cast), whichever is more (passingAnswerKeep): the cleanup discard and
// a discard cost give up another card first. At 30 life Commander
// weights price life cheaply (a 9/9's 12 expected damage is 1.44), so
// above DangerLife the removal price is what keeps the answer; the
// damage price takes over as the bot's life falls.
//
// The hold decision needs nothing more. The bot holds Alexios only in
// its own turn, and in its own turn instant removal is held for the
// opponents' turns (#6596's hold): from the next upkeep Alexios is an
// opponent's creature and the held answer prices it as one.

// passingDamage is the combat damage permanent c, held by the bot and
// passing on at the next upkeep, is expected to deal the bot over the
// opponents' next turns. Zero for anything else.
func (st *state) passingDamage(c *protocol.CardView) float64 {
	if !st.passesAway(c) || !isCreature(c) || st.view == nil {
		return 0
	}
	power := combatPower(c)
	if power <= 0 {
		return 0
	}
	var barred []string
	for _, r := range c.AttackTargetRestrictions {
		barred = append(barred, r.Player)
	}
	seats := st.view.Seats
	at := slices.IndexFunc(seats, func(s protocol.PlayerView) bool { return s.ID == st.me })
	if at < 0 || slices.Contains(barred, st.me) {
		return 0
	}
	dmg := 0.0
	for k := 1; k < len(seats); k++ {
		holder := &seats[(at+k)%len(seats)]
		if holder.Eliminated {
			continue
		}
		defenders := 0
		for i := range seats {
			s := &seats[i]
			if !s.Eliminated && s.ID != holder.ID && !slices.Contains(barred, s.ID) {
				defenders++
			}
		}
		if defenders > 0 {
			dmg += float64(power) / float64(defenders)
		}
	}
	return dmg
}

// passingDamagePrice is passingDamage(c) priced as the life it costs the
// bot.
func (st *state) passingDamagePrice(c *protocol.CardView) float64 {
	dmg := st.passingDamage(c)
	if dmg <= 0 || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	return st.w.LifeCostValue(st.myEval.Life, int(math.Round(dmg)))
}

// passingAnswerKeep is what answer card c in the bot's hand is worth
// kept for the passing permanents it can remove (Config.
// KeepAnswerForPassing): the largest passingDamagePrice among the ones
// in its legal targets. Zero with the switch off, for a card that
// declares no removal, or with no such permanent.
func (st *state) passingAnswerKeep(cfg Config, c *protocol.CardView) float64 {
	if !cfg.KeepAnswerForPassing || c == nil || !answerRemoves(c) {
		return 0
	}
	best := 0.0
	for _, id := range handLegalCards(c) {
		p := st.bf[id]
		if !st.passesAway(p) {
			continue
		}
		v := max(st.passingDamagePrice(p), cfg.RemovalConfidence*st.cardTargetValue(cfg, id))
		best = max(best, v)
	}
	return best
}

// answerRemoves reports whether card c removes what it targets: its
// statement declares "remove", or a target entry exiles it or deals it
// damage.
func answerRemoves(c *protocol.CardView) bool {
	if c.Purpose == nil {
		return false
	}
	if c.Purpose.Declares("remove") {
		return true
	}
	if c.Purpose.Targets != nil {
		for _, e := range *c.Purpose.Targets {
			if e.Damage > 0 || e.DamageIsX || e.Exiles {
				return true
			}
		}
	}
	return false
}

// handLegalCards is the card instance IDs a hand card's target slots
// accept now: the server stamps them on a hand card whether or not it
// is castable yet.
func handLegalCards(c *protocol.CardView) []string {
	var out []string
	if c.LegalTargets != nil {
		out = append(out, c.LegalTargets.Cards...)
	}
	for i := range c.Clauses {
		out = append(out, c.Clauses[i].Cards...)
	}
	return out
}
