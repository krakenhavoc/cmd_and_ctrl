package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// home_worth.go — #7640: a creature kept home that protects nothing.
//
// The attack planner charges an attacker for the defence it takes away
// (crack_back.go's keepValue, the race's home, and the flat reserve below
// ReserveLife). Three cases charge it for a defence that isn't there:
//
//   - THE CREATURE IS BORROWED (Config.BorrowedCreaturesAttack). One the
//     bot controls until end of turn is back with its owner before any
//     opponent attacks, so it is no blocker at home and no attacker next
//     turn. In judged-7cf76a49-2062-s3 a stolen Florian stayed home
//     beside a race that counted his 3 power for the turn after.
//   - THE BOT IS DEAD WHATEVER STAYS (Config.DoomedKeepsNothing). With one
//     opponent left whose next swing kills through every blocker, a
//     blocker saves nothing, yet each one was charged for how far below
//     zero the swing went (judged-08fb7250-1353-s1: 46 points a creature
//     against a 75/75 trampler).
//   - THE TABLE CAN'T ATTACK THE BOT (Config.ReserveReadsGoad). The priced
//     crack-back already skips creatures the bot goaded (goad_crack.go);
//     the flat reserve still counted them.
//
// Only the charge for leaving is dropped. What the attack itself is worth,
// and what a block costs it, are priced as before.

// --- borrowed creatures ---------------------------------------------

// borrowedCreatures is the bot's creatures another player owns whose
// control ends with this turn. The view has no field for how long a
// control lasts, so it is read off the log: this turn's last control
// entry for the permanent, and the bot's spell or ability that resolved in
// the same batch. That one must say it (the label's "gain control ...
// until end of turn") or declare it (TargetPurpose.Threatens). Anything
// else, a steal that lasts among it, is not borrowed.
func (st *state) borrowedCreatures() map[string]bool {
	seat := -1
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == st.me {
			seat = i
		}
	}
	var out map[string]bool
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if seat < 0 || c.Controller != st.me || c.Owner == "" || c.Owner == st.me || !isCreature(c) || !st.controlEndsThisTurn(seat, c.InstanceID) {
			continue
		}
		if out == nil {
			out = map[string]bool{}
		}
		out[c.InstanceID] = true
	}
	return out
}

// controlEndsThisTurn reports whether seat gained control of permanent id
// this turn from a spell or ability that gives it until end of turn.
func (st *state) controlEndsThisTurn(seat int, id string) bool {
	log := st.view.Log
	turn := st.view.Turn.Seq
	for i := len(log) - 1; i >= 0 && log[i].Turn == turn; i-- {
		if log[i].Kind != protocol.LogControl || log[i].CardID != id {
			continue
		}
		if log[i].Seat != seat || log[i].Batch == 0 {
			return false
		}
		for j := i - 1; j >= 0 && log[j].Batch == log[i].Batch; j-- {
			if log[j].Kind == protocol.LogResolve && log[j].Seat == seat {
				return st.resolvedThreaten(&log[j])
			}
		}
		return false
	}
	return false
}

// resolvedThreaten reports whether the spell or ability resolve entry e is
// about gives control until end of turn: an ability by its label, a spell
// by the purpose of the card, wherever it went.
func (st *state) resolvedThreaten(e *protocol.LogEvent) bool {
	if e.Label != "" {
		text := strings.ToLower(e.Label)
		return strings.Contains(text, "gain control of") && strings.Contains(text, "until end of turn")
	}
	for _, zone := range []map[string]*protocol.CardView{st.graveyard, st.exile, st.stack} {
		c := zone[e.CardID]
		if c == nil || c.Purpose == nil || c.Purpose.Targets == nil {
			continue
		}
		for _, t := range *c.Purpose.Targets {
			if t.Threatens {
				return true
			}
		}
	}
	return false
}

// borrowedAttack sends a borrowed creature the planner left home, at the
// seat the swing is already at, else at the seat its damage is worth most.
// It costs the bot nothing: it goes back at end of turn, and one that dies
// is its owner's loss. A creature with no power is left out, and so is an
// attack that costs mana. With a free sacrifice outlet it is left to the
// outlet, which a blocker could rob of it.
func (p *Policy) borrowedAttack(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if len(st.borrowed) == 0 || st.freeSacOutlet(p.cfg) {
		return aiseat.Decision{}, false
	}
	best, bestVal, name := -1, 0.0, ""
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil || !st.borrowed[ap.Attacker] || combatPower(atk) <= 0 ||
			def.NoDamage || def.CantLoseLife || def.Life <= 0 {
			continue
		}
		v := float64(combatPower(atk)) * p.cfg.DamageToOpponent * st.threatDamageScale(ap.Target)
		for _, b := range defenderBlockers(st, ap.Target) {
			if couldBlock(st, ap.Target, atk, b) {
				v /= 2
				break
			}
		}
		if n, _ := declaredAgainst(st, ap.Target, true); n > 0 {
			v += p.cfg.LethalBonus
		}
		if v > bestVal {
			best, bestVal, name = i, v, atk.Name
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{
		Index:  best,
		Reason: fmt.Sprintf("attack: %s goes back to its owner at end of turn", name),
	}, true
}

// --- a crack-back nothing at home stops -----------------------------

// doomedAtHomeNow reports whether the last opponent's next swing kills the
// bot with every creature it has at home (Config.DoomedKeepsNothing), read
// afresh: doomedAtHome (doomed_memo.go) is the read from st's memory.
//
// It errs toward "not doomed", because a wrong yes is an all-in that loses
// the game:
//   - only with one opponent left. With more, nobody knows which of them
//     swings at the bot, and a blocker may be the reason one doesn't;
//   - the creatures already declared this combat count as home, so sending
//     one is never what dooms the bot and frees the rest to go;
//   - every creature card in hand the open mana casts blocks too;
//   - a trampler loses what its blockers absorb (crackThrough), a menace
//     attacker counts only when fewer than two creatures could block it,
//     and double strike, infect and commander damage are not counted;
//   - the opponent need not swing with everything: the weakest quarter of
//     its attackers, at least one, stays home. A kill that needs them all
//     is one it may not make, and the bot's blockers may be why;
//   - and the attack must be worth the doubt. The opponent may hold some of
//     its swing back, and then a blocker does count, so two swings by
//     everything the bot can send must reach the opponent's life. In
//     judged-a32fe59a-1324-s3 the bot was at 3 life against fifteen small
//     tokens: 6 damage into 23 life bought nothing, and its four blockers
//     stop a swing by half of them.
func (p *Policy) doomedAtHomeNow(st *state) bool {
	if !p.cfg.DoomedKeepsNothing || st.myEval == nil || st.myEval.CantLoseLife || st.myEval.NoDamage {
		return false
	}
	// #9575 (team_last_chance.go): or both players of the last team.
	defs := p.lastOpponents(st)
	if len(defs) == 0 || 2*(st.swingPower(defs)+st.mateSwingPower(defs)) < defs[0].Life {
		return false
	}
	var home []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && (!c.Tapped || c.AttackingTarget != "") && !st.leavesHome(c) {
			home = append(home, c)
		}
	}
	if st.seat != nil {
		open := p.spareMana(st)
		for i := range st.seat.Hand.Cards {
			c := &st.seat.Hand.Cards[i]
			if isCreature(c) && manaValue(c.ManaCost, 0) <= open {
				home = append(home, c)
			}
		}
	}
	home = append(home, st.mateStandsHome()...)
	var theirs []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !isSeat(defs, c.Controller) || !st.canCrackBack(c) || hasKeyword(c, "infect") {
			continue
		}
		if hasKeyword(c, "menace") {
			able := 0
			for _, b := range home {
				if couldBlock(st, st.me, c, b) {
					able++
				}
			}
			if able >= 2 {
				continue
			}
			// One creature can't block it alone: crackThrough
			// counts a menace attacker unblocked.
		}
		theirs = append(theirs, c)
	}
	theirs = withoutWeakestQuarter(theirs)
	through := crackThrough(st, theirs, home, func(a *protocol.CardView) float64 { return float64(combatPower(a)) })
	return through >= float64(st.myEval.Life)
}

// withoutWeakestQuarter is attackers less the quarter of them, rounded up,
// with the least power.
func withoutWeakestQuarter(attackers []*protocol.CardView) []*protocol.CardView {
	order := byPower(attackers)
	order = order[:len(order)-(len(order)+3)/4]
	out := make([]*protocol.CardView, 0, len(order))
	for _, i := range order {
		out = append(out, attackers[i])
	}
	return out
}

// swingPower is the power of everything the bot can send at defs this
// combat, the creatures already attacking them included.
func (st *state) swingPower(defs []*SeatEval) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		joins := c.AttackingTarget == "" && !c.Tapped && !sickToAttack(c) && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack")
		if isSeat(defs, c.AttackingTarget) || joins {
			n += combatPower(c)
		}
	}
	return n
}

// canCrackBack reports whether opposing creature c can attack the bot on
// its controller's next turn, as the board stands.
func (st *state) canCrackBack(c *protocol.CardView) bool {
	return isCreature(c) && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack") && combatPower(c) > 0 &&
		!(c.Tapped && c.Counters["stun"] > 0) && !st.goadedAway(c)
}

// --- the flat reserve -----------------------------------------------

// reserveGuardsNothing reports whether the bodies the flat reserve
// (AttackReserve below ReserveLife) keeps home have nothing to stop: the
// bot is doomed whatever stays, or it goaded every creature that could
// otherwise attack it. The second needs at least one goaded creature, so a
// board with nothing to swing keeps today's reading.
func (p *Policy) reserveGuardsNothing(st *state) bool {
	if p.ownTurnNext(st) {
		// #8283 (extra_turn_crack.go): the bot untaps before anyone swings.
		return true
	}
	if p.doomedAtHome(st) {
		return true
	}
	if !p.cfg.ReserveReadsGoad {
		return false
	}
	goaded := false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.evals[c.Controller] == nil || c.Controller == st.me || !isCreature(c) {
			continue
		}
		if st.goadedAway(c) {
			goaded = true
		} else if combatPower(c) > 0 && !hasKeyword(c, "defender") {
			return false
		}
	}
	return goaded
}
