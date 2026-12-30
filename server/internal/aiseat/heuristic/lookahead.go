package heuristic

import (
	"context"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookahead.go: a one-turn-cycle lookahead over the heuristic's own
// board model that reads more than board combat (#6642,
// Config.Lookahead, off by default).
//
// The S75 spike (#6642) took the LookaheadWidth best main-phase casts
// by today's price, played each one turn cycle forward (the crack-back
// at the bot, then the bot's next swing) and added the forecast's
// change to its price. It lost, because the forecast saw one channel,
// board combat: a creature or a removal pick changed it, a land, a
// rock, a draw or a drain did not, so the forecast was a bonus to any
// body over anything else. Round 11 removed the bias by re-ranking only
// the casts that channel can see; that version agreed with today's
// price on all but one decision in a thousand.
//
// This version reads four channels of the next turn cycle, so a cast
// the combat channel cannot see is still compared on what it leaves:
//
//   - combat: the crack-back at the bot's untapped creatures and the
//     bot's next swing at its best seat (forecast);
//   - mana: the mana a turn a new repeatable source or a ramp spell's
//     lands add, priced by how much of the bot's deficit it closes
//     (rampFor, ADR 0126 §2);
//   - cards: the cards a draw or tutor puts in hand, less those it
//     discards, at Weights.Hand;
//   - drain: the life each opponent loses, at DamageToOpponent and the
//     seat's threat scale, and taken off that seat's life before the
//     next swing, so a drain that sets up lethal is seen as one.
//
// The rest of round 11's guards stay: nothing is adjusted while a land
// drop is on offer, a cast none of the channels reads is never moved,
// and each candidate's adjustment is its forecast less the forecast of
// today's best cast, so the best cast's price is unchanged.
//
// #9920 found that version still flipped casts and passes: a cast it
// raised above today's best beat a hold-up, and the channels counted a
// draw's cards a second time. With LookaheadKeepPrices the forecast only
// re-ranks the casts weighed, handing out today's prices in its order;
// with LookaheadChannelsOffset the mana, cards and drain channels only
// make up the best body's lead in the combat channel.
//
// The work is deterministic, never a wall clock, so lockstep tables
// replay: at most LookaheadWidth forecasts per decision, none on a
// battlefield bigger than LookaheadMaxCards.

// LookaheadConfig is DefaultConfig with the lookahead on, every channel
// and the survival term with it: what the arena seats as
// `heuristic-lookahead` and `boteval strength --current
// heuristic-lookahead` asks the suite.
func LookaheadConfig() Config {
	c := DefaultConfig()
	c.Lookahead = true
	c.LookaheadSurvival = true
	c.LookaheadChannels = true
	c.LookaheadKeepPrices = true
	c.LookaheadChannelsOffset = true
	c.LookaheadKeepsCommander = true
	c.LookaheadReadsBestPick = true
	return c
}

// lookCand is one candidate the lookahead weighs.
type lookCand struct {
	index  int
	value  float64
	reason string
	move   legal.Move
}

// topCands is the width best of cands by value, best first, stable on
// enumeration order.
func topCands(cands []lookCand, width int) []lookCand {
	out := append([]lookCand(nil), cands...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].value > out[j].value })
	if len(out) > width {
		out = out[:width]
	}
	return out
}

// lookaheadOn reports whether this decision may look ahead.
func (p *Policy) lookaheadOn(st *state) bool {
	return p.cfg.Lookahead && p.cfg.LookaheadWidth > 1 && len(st.opps) > 0 && st.myEval != nil &&
		(p.cfg.LookaheadMaxCards <= 0 || len(st.view.Battlefield.Cards) <= p.cfg.LookaheadMaxCards)
}

// forecast is the one-turn-cycle value of the battlefield `cards`, with
// lifeDown taken off each opponent's life. crack adds the crack-back.
func (p *Policy) forecast(st *state, cards []protocol.CardView, lifeDown map[string]int, crack bool) float64 {
	ns := p.forecastState(st, cards)
	f := 0.0
	if crack {
		eq, k := p.crackBackThreat(ns, homeBlockers(ns))
		f -= p.crackCost(ns, eq, k)
	}
	var mine []*protocol.CardView
	for i := range cards {
		c := &cards[i]
		if c.Controller == st.me && isCreature(c) && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack") && combatPower(c) > 0 {
			mine = append(mine, c)
		}
	}
	if len(mine) == 0 {
		return f
	}
	best := 0.0
	for _, o := range st.opps {
		life := o.Life - lifeDown[o.ID]
		if life <= 0 || o.Eliminated {
			continue
		}
		var blockers []*protocol.CardView
		for i := range cards {
			c := &cards[i]
			if c.Controller == o.ID && isCreature(c) {
				blockers = append(blockers, c) // untapped by then
			}
		}
		through := unblockedPower(ns, o.ID, mine, blockers)
		v := float64(min(through, life)) * p.cfg.DamageToOpponent * st.threatDamageScale(o.ID)
		if through >= life {
			v += p.cfg.NextKillBonus
		}
		best = max(best, v)
	}
	return f + p.cfg.LookaheadNextTurn*best
}

// forecastState is st with the battlefield `cards`.
func (p *Policy) forecastState(st *state, cards []protocol.CardView) *state {
	view := *st.view
	view.Battlefield.Cards = cards
	view.Battlefield.Count = len(cards)
	ns := *st
	ns.view = &view
	ns.bf = make(map[string]*protocol.CardView, len(cards))
	for i := range cards {
		ns.bf[cards[i].InstanceID] = &cards[i]
	}
	ns.attach = newAttachIndex(cards)
	ns.noBlock = nil
	return &ns
}

// copyCards is the battlefield as a slice the forecast may change.
func copyCards(st *state) []protocol.CardView {
	return append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
}

func dropCards(cards []protocol.CardView, gone map[string]bool) []protocol.CardView {
	if len(gone) == 0 {
		return cards
	}
	out := cards[:0]
	for _, c := range cards {
		if !gone[c.InstanceID] {
			out = append(out, c)
		}
	}
	return out
}

// outlook is what one cast leaves for the next turn cycle, as far as
// the forecast reads it.
type outlook struct {
	// cards is the battlefield once it resolves: its creature on it,
	// each opposing permanent its declared purpose removes gone.
	cards []protocol.CardView
	// mana is the mana a turn it adds: a new repeatable source's, and
	// the lands a ramp purpose puts onto the battlefield.
	mana int
	// drawn is the cards it puts in the bot's hand (draws and tutors),
	// less the cards it discards.
	drawn float64
	// drain is the life each opponent loses to it.
	drain int
	// card is the card cast, left out of the mana the bot wants.
	card *protocol.CardView
	// read is set when any channel reads the cast.
	read bool
}

// afterCast is cast move m's outlook. ok is false when m is not a cast
// of a card the bot can see.
func (p *Policy) afterCast(st *state, m legal.Move) (outlook, bool) {
	if m.Kind != legal.KindCast {
		return outlook{}, false
	}
	cp := decode[castParams](m.Params)
	card := st.mine[cp.InstanceID]
	if card == nil {
		card = st.graveyard[cp.InstanceID]
	}
	if card == nil && st.exile != nil {
		card = st.exile[cp.InstanceID]
	}
	if card == nil {
		return outlook{}, false
	}
	o := outlook{cards: copyCards(st), card: card}
	if isCreature(card) {
		c := *card
		c.Controller = st.me
		c.Tapped = false
		c.SummoningSick = !hasKeyword(card, "haste")
		c.DamageMarked = 0
		o.cards = append(o.cards, c)
		o.read = true
	}
	gone := map[string]bool{}
	for _, t := range spellTargets(card, cp) {
		tc := st.bf[t.ID]
		if tc == nil || tc.Controller == st.me || !removalPick(card, cp, t) {
			continue
		}
		if e := castEntryFor(card, cp, t); e != nil && (e.Damage > 0 || e.DamageIsX) {
			dmg := e.Damage
			if e.DamageIsX {
				dmg = cp.XValue
			}
			if !isCreature(tc) || !damageKills(card, tc, dmg) {
				continue
			}
		}
		gone[t.ID] = true
		o.read = true
	}
	o.cards = dropCards(o.cards, gone)
	if !p.cfg.LookaheadChannels {
		return o, o.read
	}
	ps := castPurpose(card, cp)
	if isPermanentSpell(card) && !isLand(card) {
		o.mana += p.castMana(card, cp) // #7811
	}
	o.mana += ps.lands
	// Net of what it discards: a loot is card quality, not cards.
	o.drawn = max(st.drawnCards(ps, cp.XValue, false)+float64(ps.tutors-ps.discards), 0)
	if pv := card.Purpose; pv != nil {
		o.drain = pv.DamageEachOpponent + pv.LoseLifeEachOpponent
		if pv.LoseLifeEachOpponentX {
			o.drain += max(cp.XValue, 0)
		}
	}
	if o.mana > 0 || o.drawn > 0 || o.drain > 0 {
		o.read = true
	}
	return o, o.read
}

// outlookValue is the forecast of outlook o: the combat channel on its
// battlefield, with its drain off each opponent's life, plus the mana,
// cards and drain channels, all discounted by LookaheadNextTurn for
// what the opponents do before the bot uses them.
func (p *Policy) outlookValue(st *state, o outlook) float64 {
	combat, channels := p.outlookParts(st, o)
	return combat + channels
}

// outlookParts is outlookValue in its two parts: the combat channel on
// the battlefield o leaves, and the mana, cards and drain channels,
// discounted by LookaheadNextTurn.
func (p *Policy) outlookParts(st *state, o outlook) (combat, channels float64) {
	var lifeDown map[string]int
	extra := 0.0
	if o.drain > 0 {
		lifeDown = make(map[string]int, len(st.opps))
		for _, op := range st.opps {
			lifeDown[op.ID] = o.drain * st.eachLossOn(op.ID, true)
		}
		for _, op := range st.oneLifeEach(st.opps) {
			if op.Eliminated || op.Life <= 0 {
				delete(lifeDown, op.ID)
				continue
			}
			extra += float64(min(lifeDown[op.ID], op.Life)) * p.cfg.DamageToOpponent * st.threatDamageScale(op.ID)
		}
	}
	if o.mana > 0 {
		extra += p.rampFor(st, o.card, o.mana)
	}
	extra += st.w.Hand * o.drawn
	return p.forecast(st, o.cards, lifeDown, true), p.cfg.LookaheadNextTurn * extra
}

// lookaheadCasts is the forecast's adjustment to the best modelled
// cast candidates of a main phase, by move index, relative to today's
// best cast. nil when today's best cast is not modelled.
func (p *Policy) lookaheadCasts(st *state, cands []lookCand) map[int]float64 {
	if !p.lookaheadOn(st) || len(cands) < 2 {
		return nil
	}
	top := topCands(cands, p.cfg.LookaheadWidth)
	fore := make([]float64, len(top))
	combat := make([]float64, len(top))
	channels := make([]float64, len(top))
	modelled := make([]bool, len(top))
	for k, c := range top {
		o, ok := p.afterCast(st, c.move)
		if !ok {
			if k == 0 {
				return nil
			}
			continue
		}
		combat[k], channels[k] = p.outlookParts(st, o)
		fore[k], modelled[k] = combat[k]+channels[k], true
	}
	if p.cfg.LookaheadChannelsOffset {
		// #9920: today's price already counts what a cast draws, ramps
		// and drains, so the channels only make up a body's lead in the
		// combat channel; they never give a cast a lead of their own.
		lead, seen := 0.0, false
		for k := range top {
			if modelled[k] && (!seen || combat[k] > lead) {
				lead, seen = combat[k], true
			}
		}
		for k := range top {
			if modelled[k] {
				fore[k] = combat[k] + min(channels[k], max(0, lead-combat[k]))
			}
		}
	}
	out := map[int]float64{}
	for k := 1; k < len(top); k++ {
		if !modelled[k] {
			continue
		}
		if d := p.cfg.LookaheadWeight * (fore[k] - fore[0]); d != 0 {
			out[top[k].index] = d
		}
	}
	return out
}

// lookaheadSurvival is what each modelled cast is worth by the deaths
// it takes out of the crack-back: CrackBackDeath for each opponent whose
// swing alone would kill the bot now and would not after the cast,
// shared among the opponents (crackCost's death part). Today's price
// prices a body by its board value, not by the lethal swing it stops,
// and nothing else changes that channel, so this compares across every
// kind of move. nil when no crack-back is lethal now.
func (p *Policy) lookaheadSurvival(st *state, cands []lookCand) map[int]float64 {
	if !p.cfg.LookaheadSurvival || !p.lookaheadOn(st) || len(cands) == 0 {
		return nil
	}
	now := p.crackBackKillers(st, homeBlockers(st))
	if now == 0 {
		return nil
	}
	out := map[int]float64{}
	for _, c := range topCands(cands, p.cfg.LookaheadWidth) {
		o, ok := p.afterCast(st, c.move)
		if !ok {
			continue
		}
		ns := p.forecastState(st, o.cards)
		after := p.crackBackKillers(ns, homeBlockers(ns))
		if after < now {
			out[c.index] = p.cfg.CrackBackDeath * float64(now-after) / float64(max(len(st.opps), 1))
		}
	}
	return out
}

// lookaheadPrices is the forecast's adjustment, in the bot's own main
// phase, to the casts that clear the bar and are not held. nil when the
// lookahead does not apply or a land drop is on offer.
func (p *Policy) lookaheadPrices(ctx context.Context, st *state, moves []legal.Move, threshold float64, pre map[int]heldPick) map[int]float64 {
	if !st.sorcerySpeed || !p.lookaheadOn(st) {
		return nil
	}
	land := false
	for i := range moves {
		if moves[i].Kind == legal.KindLand {
			land = true
		}
	}
	var cands []lookCand
	for i := range moves {
		if i%16 == 0 && ctx.Err() != nil {
			return nil
		}
		if moves[i].Kind != legal.KindCast {
			continue
		}
		var v float64
		var reason string
		if pv, ok := pre[i]; ok {
			v, reason = pv.value, pv.reason
		} else {
			v, reason = p.valueOf(st, moves[i])
		}
		if v <= threshold || p.holdsRemoval(st, moves[i]) || p.weakPickWaits(st, moves[i], v) || p.holdsDraw(st, moves[i]) || p.holdsFlash(st, moves[i]) || p.holdsFuel(st, moves, moves[i], v) ||
			(p.cfg.SinkManaLast && p.manaSink(st, moves[i])) {
			continue
		}
		cands = append(cands, lookCand{index: i, value: v, reason: reason, move: p.lookaheadMove(st, moves, i, v)})
	}
	out := map[int]float64{}
	if !land {
		out = p.lookaheadCasts(st, cands)
		if out == nil {
			out = map[int]float64{}
		}
	}
	survival := p.lookaheadSurvival(st, cands)
	for i, d := range survival {
		out[i] += d
	}
	if p.cfg.LookaheadKeepPrices {
		// A flash cast held for an opponent's turn keeps its own price
		// and lends it to no other cast: the pass it becomes is
		// compared against that price (flashToEndStep). So does the
		// bot's own commander (lookahead_commander.go, #10180).
		var free []lookCand
		for _, c := range cands {
			if p.planHoldsFlash(st, c.move) || p.lookaheadKeepsCommander(st, c.move, survival, c.index) {
				delete(out, c.index)
				continue
			}
			free = append(free, c)
		}
		return keepPrices(free, out)
	}
	return out
}

// keepPrices turns the forecast's adjustments into a re-ranking (#9920):
// the casts weighed keep between them the prices today's model gave
// them, the highest going to the best by price plus adjustment. A cast
// moves only by swapping prices with another, so the best cast's price,
// which a hold-up and the pass bar compare against, is today's.
func keepPrices(cands []lookCand, adj map[int]float64) map[int]float64 {
	if len(adj) == 0 {
		return adj
	}
	byPrice := append([]lookCand(nil), cands...)
	sort.SliceStable(byPrice, func(i, j int) bool { return byPrice[i].value > byPrice[j].value })
	byScore := append([]lookCand(nil), cands...)
	sort.SliceStable(byScore, func(i, j int) bool {
		si, sj := byScore[i].value+adj[byScore[i].index], byScore[j].value+adj[byScore[j].index]
		if si != sj {
			return si > sj
		}
		return byScore[i].value > byScore[j].value
	})
	out := map[int]float64{}
	for k, c := range byScore {
		if d := byPrice[k].value - c.value; d != 0 {
			out[c.index] = d
		}
	}
	return out
}
