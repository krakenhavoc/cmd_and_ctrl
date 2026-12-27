package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_push.go is #3615's Config.TrimLethalPush: an all-in swing is
// aimed at one seat, and stops once that seat is dead.
//
// lethalPush asks of every opponent whether everything the bot could
// still send would kill it, and each attacker at a seat that answers
// yes earns LethalBonus. Two things went wrong with that at a
// four-player table, both read off the curated decks' decision logs:
//
//   - Overkill. The bonus stayed on after the attackers already
//     declared had made the kill sure, so the bot sent everything: four
//     creatures, 29 power, at a seat on 6 that its three fliers alone
//     killed, and a seat on 8 died to the crack-back the ground
//     creature would have blocked. Twelve attackers went at a seat on 4.
//   - A split. Two seats could each be killed by the whole team, so
//     both were offered the bonus and the attackers went where each one
//     priced best, which is how a swing kills neither.
//
// With the knob on, a seat the attackers already declared at it kill
// on their own (the same blocking model lethalPush uses) is secured:
// no more attackers go at it, and it leaves the push. Of the seats
// still in the push, one is kept: the one with the least life left
// once the attackers already at it connect, the highest threat on a
// tie (st.opps is threat-ranked). That is the kill that needs the
// fewest of what is left, which leaves the most for a second kill or
// for the reserve. Whatever
// is left after the kill is priced as an ordinary attack, so the
// reserve below ReserveLife applies to it again. lethalPush itself
// counts only creatures not yet declared, so a second kill in the same
// turn is still found, from what the first one did not need.

// trimLethalPush narrows push in place as above, and returns the seats
// the declared attackers already kill. Both are no-ops with the knob
// off.
func (p *Policy) trimLethalPush(st *state, push map[string]bool) (secured map[string]bool) {
	if !p.cfg.TrimLethalPush {
		return nil
	}
	secured = map[string]bool{}
	for _, o := range st.opps {
		if committedKill(st, o) || p.trackKill(st, o, st.withActivatedPumps(committedAttackers(st, o))) {
			secured[o.ID] = true
			delete(push, o.ID)
		}
	}
	if len(push) < 2 {
		return secured
	}
	keep, need := "", 0
	for _, o := range st.opps {
		if !push[o.ID] {
			continue
		}
		if n := o.Life - committedPower(st, o); keep == "" || n < need {
			keep, need = o.ID, n
		}
	}
	for id := range push {
		if id != keep {
			delete(push, id)
		}
	}
	return secured
}

// winningSwing is #6610's last word on an all-in swing: when the
// attackers already declared kill every opponent still in the game
// (each one secured), the swing wins the game if it connects, and no
// creature is worth keeping home. The spare attackers go at the
// secured seat with the least damage to spare, for margin against a
// trick or a fog. It returns the seat, "" when the swing does not win
// the game or the Config does not look (Config.SearchLethal).
func (p *Policy) winningSwing(st *state, secured map[string]bool) string {
	if !p.cfg.SearchLethal || len(secured) == 0 {
		return ""
	}
	seat, spare := "", 0
	for _, o := range st.opps {
		if o.Eliminated || o.Life <= 0 {
			continue
		}
		if !secured[o.ID] {
			return ""
		}
		if m := committedPower(st, o) - o.Life; seat == "" || m < spare {
			seat, spare = o.ID, m
		}
	}
	return seat
}

// marginAttack is the attack at seat, as winningSwing sends it, of the
// spare attacker that adds the most damage through the seat's best
// blocks. One that adds none (a Bear the seat's Giant blocks) stays
// home.
func (p *Policy) marginAttack(st *state, moves []legal.Move, seat string) (aiseat.Decision, bool) {
	var committed []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && c.AttackingTarget == seat {
			committed = append(committed, c)
		}
	}
	blockers := defenderBlockers(st, seat)
	base := lethalCombat(st, seat, committed, blockers)
	best, bestGain := -1, 0
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		if atk == nil || ap.Target != seat || combatPower(atk) <= 0 {
			continue
		}
		if gain := lethalCombat(st, seat, append(committed[:len(committed):len(committed)], atk), blockers) - base; gain > bestGain {
			best, bestGain = i, gain
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: "attack: the swing wins the game, margin at the thinnest kill"}, true
}

// committedKill reports whether the creatures already attacking a seat
// kill it on their own, blocked as well as the seat can block them
// (unblockedPower).
func committedKill(st *state, def *SeatEval) bool {
	return def.Life > 0 && !def.CantLoseLife && committedPower(st, def) >= def.Life
}

// committedPower is the damage the creatures already attacking a seat
// put through its best blocks.
func committedPower(st *state, def *SeatEval) int {
	attackers := committedAttackers(st, def)
	if len(attackers) == 0 {
		return 0
	}
	// #7058: with the activated team pumps still to be paid for.
	attackers = st.withActivatedPumps(attackers)
	// #9101: and an attacker's own (self_pumps.go), the best of them.
	best := 0
	for _, sw := range st.selfPumpSwings(attackers) {
		if st.trimLethal {
			best = max(best, lethalCombat(st, def.ID, sw, defenderBlockers(st, def.ID)))
		} else {
			best = max(best, unblockedPower(st, def.ID, sw, defenderBlockers(st, def.ID)))
		}
	}
	return best
}

// committedAttackers is the bot's creatures already attacking def.
func committedAttackers(st *state, def *SeatEval) []*protocol.CardView {
	var attackers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && c.AttackingTarget == def.ID {
			attackers = append(attackers, c)
		}
	}
	return attackers
}

// answerableKill is #6970's Config.MarginAtAnswerableKill: the seat whose
// kill the attackers already declared secure but whose defender can
// still answer it, so the spare attackers join it for margin before any
// goes at another seat for chip damage. "" when there is none.
//
// trimLethalPush stops sending attackers at a secured seat, and the ones
// left were priced on their own ("free damage" at +0.14), so in round
// 12's judged games (#3615) two Human tokens went at heuristic3 while
// heuristic0, on 8 with open mana, flashed in Shimmer Myr to block
// Ajani's Pridemate and lived on 2: the two Humans were exactly the 2
// (game b42e93c8, turn 20). A secured kill is answerable when its
// defender has an untapped mana source and a card in hand (a flash
// blocker, removal, a fog) and the damage to spare is less than the most
// one committed attacker puts through: one answer to that attacker
// would save the seat. With no other kill on offer, the seat with the
// least damage to spare is the one returned.
func (p *Policy) answerableKill(st *state, secured, push map[string]bool) string {
	if !p.cfg.MarginAtAnswerableKill || len(secured) == 0 || len(push) > 0 {
		return ""
	}
	seat, least := "", 0
	for _, o := range st.opps {
		if !secured[o.ID] || o.Eliminated || o.Life <= 0 || o.UntappedMana == 0 || o.Hand == 0 {
			continue
		}
		if p.cfg.MarginReadsAnswerMana && !st.answerMana(o.ID) {
			continue
		}
		attackers := committedAttackers(st, o)
		spare := committedPower(st, o) - o.Life
		most := 0
		for _, a := range attackers {
			most = max(most, combatPower(a))
		}
		if spare >= most {
			continue
		}
		if seat == "" || spare < least {
			seat, least = o.ID, spare
		}
	}
	return seat
}

// answerMana is Config.MarginReadsAnswerMana (#7150): whether seat's untapped
// permanents make mana an answer in hand could be cast for, which is any
// coloured mana, or two or more. In judged-8f93164a-1548-s1 the defender's
// one untapped source was Labyrinth of Skophos, for {C}, and answerableKill
// sent Aurelia's 18 damage after a kill no card castable for {C} would stop.
// A land whose mana the view does not say counts as coloured.
func (st *state) answerMana(seat string) bool {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !producesMana(c) {
			continue
		}
		if len(c.ManaAbilities) == 0 {
			return true
		}
		most := 0
		for j := range c.ManaAbilities {
			units := abilityUnits(&c.ManaAbilities[j])
			if colouredAny(units) {
				return true
			}
			most = max(most, len(units))
		}
		if n += most; n > 1 {
			return true
		}
	}
	return false
}
