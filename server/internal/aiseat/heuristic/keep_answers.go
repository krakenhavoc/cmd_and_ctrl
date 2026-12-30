package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_answers.go is #6626's Config.KeepAnswers: the only instant
// answers in hand are kept for a real threat.
//
// The round-5 judged games had the bot exile Veyran, a 2/2 commander
// with nothing behind it, with Swords to Plowshares in the end step at
// 40 life (it comes back for {2} more), and spend Utter End, its only
// answer to Purphoros, on a Mind Stone in an opponent's draw step. Each
// cast cleared the bar on its own: the target's removal price less the
// card. What it did not count is what holding the card is worth: an
// instant answer kept is an answer to whatever is cast next.
//
// So an instant that removes an opposing permanent waits when what it
// removes is priced below KeepAnswerThreat shared among the instant
// answers in hand (this one included), while an opponent still holds a
// card to cast. A damage pick is not kept: it is priced by whether it
// kills, and a Gut Shot that kills a 1/1 kills no Sheoldred later. Two
// answers keep each other cheap; one is kept for a
// target worth KeepAnswerThreat (a Sheoldred, a Purphoros leading the
// table), not a mana rock or a small commander.
//
// The cast is not kept when it answers something: an opponent's spell or
// ability on the stack that targets its pick (any opponent's item before
// Config.KeepAnswersThroughStack, keep_answers_stack.go), or a pick in
// combat against the bot. Nor when it
// opens this turn's attack (hold_removal.go's reason to cast removal at
// sorcery speed). A kept cast is treated as held removal: it is not the
// window's best move, and the hold-up plan keeps its mana open.

// keepAnswerThreat is Config.KeepAnswerThreat's default: about the
// removal price of a 4/4 that would lead its table, above a 2/2
// commander (3.1 in judged-152bdc18-352-s2) and below Sheoldred, the
// Apocalypse (9.8 in judged-e3028884-1446-s3).
const keepAnswerThreat = 4.0

// keepsAnswer reports whether m is an instant answer kept for a real
// threat (Config.KeepAnswers). fights is holdsRemovalUnless's.
func (p *Policy) keepsAnswer(st *state, m legal.Move, fights func(id string) bool) bool {
	if !p.cfg.KeepAnswers || m.Kind != legal.KindCast || st.seat == nil {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	sorcery := p.cfg.KeepSorceryAnswers && card != nil && isType(card, "sorcery")
	if card == nil || !isType(card, "instant") && !sorcery || isPermanentSpell(card) {
		return false
	}
	if st.stackReleasesAnswer(p.cfg, card, cp) {
		// keep_answers_stack.go: an opponent's item it may answer.
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 || !st.opponentsHoldCards() {
		return false
	}
	opensAttack := st.myTurn && attackAhead(st.step)
	var threat float64
	for _, t := range targets {
		if t.Kind != "card" {
			return false
		}
		bc := st.bf[t.ID]
		if bc == nil || bc.Controller == st.me || !p.keptRemovalPick(card, cp, t) || fights(bc.InstanceID) {
			return false
		}
		if e := castEntryFor(card, cp, t); e != nil && (e.Damage > 0 || e.DamageIsX || e.DamagePerTapped > 0) {
			// Damage is priced by whether it kills, and a spell that
			// kills this target may not kill a bigger one: no reserve.
			return false
		}
		if opensAttack && isCreature(bc) && p.removalOpens(st, card, cp, t, bc) > p.cfg.PassThreshold {
			return false
		}
		threat += st.cardTargetValue(p.cfg, t.ID)
	}
	n := st.instantAnswers(p.cfg)
	if sorcery {
		n += st.sorceryAnswers()
	}
	if p.cfg.KeepAnswersForCommanders && st.uncastOpposingCommanders() > 0 {
		// #8399 (keep_answers_commanders.go): one answer is the uncast
		// commanders', so it is not spare.
		n--
	}
	floor := 0.0
	if p.cfg.KeepAnswersForLethalCommander && st.lethalCommanderWaiting() {
		// #10322 (keep_answers_commanders.go): one answer is the
		// commander whose next hit kills the bot, and the last one waits
		// for it unless the target is worth the game too.
		n--
		if n <= 0 {
			floor = p.cfg.LethalBonus
		}
	}
	if p.cfg.KeepOverloadAnswers && forgoesSweep(card, cp) {
		// #8438 (keep_overload.go): no answer beside it is its sweep.
		n = 1
	}
	return threat < max(p.cfg.KeepAnswerThreat/float64(max(n, 1)), floor)
}

// instantAnswers counts the instants in the bot's hand that remove a
// permanent: their statement declares "remove", or a target entry deals
// damage or exiles.
func (st *state) instantAnswers(cfg Config) int {
	n := 0
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if cfg.KeepAnswersSkipsCounters && countersOnly(c) {
			// #7717 (keep_answers_counters.go): it removes no permanent.
			continue
		}
		if instantAnswer(c) {
			n++
		}
	}
	return n
}

// instantAnswer reports whether hand card c is one instantAnswers counts.
func instantAnswer(c *protocol.CardView) bool {
	return isType(c, "instant") && answerPurpose(c)
}

// answerPurpose reports whether hand card c's purpose removes a
// permanent: it declares "remove", or a target entry deals damage or
// exiles.
func answerPurpose(c *protocol.CardView) bool {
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

// opponentsHoldCards reports whether a live opponent has a card in hand:
// a threat still to come.
func (st *state) opponentsHoldCards() bool {
	for _, o := range st.opps {
		if o.Hand > 0 {
			return true
		}
	}
	return false
}

// dividedDamageValue prices a divided pick ("X damage divided among any
// number of target creatures and/or planeswalkers your opponents
// control", Ureni) by its shares: a target is removed only where its
// share is lethal, and a share that cannot kill its target buys nothing.
// Ureni's X of 3 put 1 on Lion Sash and 2 on a 7/7 Old Gnawbone in
// judged-7e6d0215-649-s1. Read only when every pick is an opposing
// creature or planeswalker, the shape of a divided damage clause (a
// divided counter clause picks the bot's own). ok is false otherwise,
// and with Config.KeepAnswers off.
func (st *state) dividedDamageValue(cfg Config, ch *protocol.PendingChoiceView, targets []targetRef, dist map[string]int) (float64, bool) {
	if !cfg.KeepAnswers || ch == nil || ch.PickTarget == nil || ch.PickTarget.Divide == nil || len(targets) == 0 {
		return 0, false
	}
	if len(dist) == 0 {
		// #6763: a one-pick prompt (Polukranos' X of 1) carries no
		// distribution: its one target takes the whole total.
		if len(targets) != 1 || ch.PickTarget.Divide.Total <= 0 {
			return 0, false
		}
		dist = map[string]int{targets[0].ID: ch.PickTarget.Divide.Total}
	}
	src := st.bf[ch.Source]
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || c.Controller == st.me {
			return 0, false
		}
		share := dist[t.ID]
		var dies bool
		switch {
		case isCreature(c):
			dies = damageKills(src, c, share)
		case isType(c, "planeswalker"):
			dies = share > 0 && share >= c.Counters["loyalty"]
		default:
			return 0, false
		}
		if dies {
			v += st.cardTargetValue(cfg, t.ID)
		}
	}
	return v, true
}
