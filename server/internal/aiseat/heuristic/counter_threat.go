package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_threat.go is #6657's Config.PriceCounterThreat: a counter on
// an opponent's spell is priced by what that spell would do to the bot,
// and kept for a spell worth it.
//
// counter_relevance.go already prices a spell at nothing when another
// counter takes it or it is aimed only at a third seat. Every other
// spell was worth the flat CounterValue, so in the round-7 judged games
// the bot spent Mana Drain on a Preordain, Counterspell on a Faithless
// Looting, An Offer You Can't Refuse on an Arcane Signet and Force of
// Negation (pitching a second card) on a Night's Whisper, and passed on
// a Damnation that took its commander while its opponents lost a 3/1 and
// a 4/2.
//
// The price, in the board's own units:
//
//   - a declared sweep: what it costs the bot, the fall in ScoreEval
//     with what it removes taken off each seat's board (the caster's
//     opponents-only sweeps spare the caster). A wipe that hurts the
//     table's leader more than the bot is worth nothing or less to
//     counter: that is politics, letting it resolve;
//   - a spell aimed at the bot's own permanents: what it removes
//     (permanentValue of each, and with Config.CounterReadsYield what
//     its declared rows will yield, #7204), and CounterValue for one at a spell of
//     the bot's on the stack (a counter war) or at the bot itself;
//   - a permanent spell: the body it puts on the table, as the board
//     prices it, and its yield, times leaderBoost for the table's leader;
//   - anything else (a draw, a ramp spell, a token maker): SpellPerMana
//     a mana of its mana value, X included, times counterSpellShare.
//
// And it is kept (keepsCounter): while an opponent still holds a card,
// a counter is not spent on a spell priced below KeepCounterThreat for
// each card the cast spends (a pitched card is a second), shared among
// the counters the bot can point at it, and scaled by the threats still
// to come: the live opponents' mean hand over four, capped at one. A counter that protects a spell
// of the bot's is never kept: a counter war is fought with what is held.
// The reserve is #6626's KeepAnswerThreat read for the stack: one
// counter waits for a Wurmcoil, a wipe at the bot or a planeswalker, two
// can take a 2/2 that matters.

// counterSpellShare is the share of SpellPerMana per mana value a
// nonpermanent spell with no sweep and no target of the bot's is priced
// at: a Divination is two cards for its caster, not a threat to the bot.
const counterSpellShare = 0.5

// keepCounterThreat is Config.KeepCounterThreat's default, the same
// bar as keepAnswerThreat: above a 2/2 with a keyword (Generous
// Plunderer, 3.9) and a four-mana draw (2.4), below a Wurmcoil Engine
// or a wipe that takes the bot's commander.
const keepCounterThreat = 4.0

// counterThreat is what countering spell c, an opponent's on the stack,
// is worth to the bot. ok is false when the stack item cannot be read,
// and the caller keeps CounterValue.
func (st *state) counterThreat(cfg Config, c *protocol.CardView) (float64, bool) {
	v, _, ok := st.counterThreatOf(cfg, c)
	return v, ok
}

// counterThreatOf is counterThreat, and whether the spell is aimed at a
// spell of the bot's on the stack (a counter war).
func (st *state) counterThreatOf(cfg Config, c *protocol.CardView) (v float64, war, ok bool) {
	var item *protocol.StackItemView
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.SourceCardID == c.InstanceID && it.Kind == "spell" {
			item = it
			break
		}
	}
	if item == nil {
		return 0, false, false
	}
	sweep := false
	for _, p := range stackItemPurposes(c, item) {
		if p.Sweep == nil {
			continue
		}
		sweep = true
		v += st.sweepCostBy(cfg, p.Sweep, item.Controller, item.XValue)
	}
	aimed := false
	for _, ref := range item.Targets {
		switch ref.Kind {
		case "player":
			if ref.ID == st.me {
				if cfg.CounterPlayerTargetByHarm && harmlessPlayerTarget(c, item) {
					// #8571 (counter_player_target.go): Gitaxian
					// Probe names the bot and does nothing to it.
					continue
				}
				aimed = true
				v += cfg.CounterValue
			}
			continue
		}
		if bc := st.bf[ref.ID]; bc != nil {
			if bc.Controller == st.me {
				aimed = true
				if cfg.PriceCounterSaves && st.savedByNothing(cfg, bc, c.InstanceID) {
					// #6717: other removal on the stack takes it anyway.
					continue
				}
				if st.altPaid[bc.InstanceID] {
					// #7976 (alt_cost_sacrifice.go): the counter's own
					// cost sacrifices it.
					continue
				}
				saved := st.permanentValue(bc)
				// #8568 (counter_commander.go): and, for its own
				// commander, the command zone's price.
				saved += st.counterCommanderSave(cfg, c, item, bc, ref.Slot)
				if cfg.CounterReadsYield {
					// #7204: Doom Blade at the bot's Consecrated Sphinx
					// takes the cards it would draw, not only a 4/6.
					saved += st.yieldFor(cfg, bc, st.me)
				}
				// #9102 (counter_forgone_gift.go): less Pongify's Ape.
				v += saved - st.counterForgoneGift(cfg, c, item, bc, ref.Slot, saved)
			}
			continue
		}
		if sc := st.stack[ref.ID]; sc != nil && sc.Controller == st.me {
			aimed, war = true, true
			v += cfg.CounterValue
		}
	}
	if s := st.shieldedPickValue(cfg, item); s > 0 {
		// #7629 (counter_shield.go): it saves what the bot's spell takes.
		aimed, war = true, true
		v += s
	}
	switch {
	case sweep || aimed:
	case cfg.CounterOneShotByEffect && oneShotPermanent(c):
		// #8495 (counter_one_shot.go): Wayfarer's Bauble by the land it
		// fetches, not its body.
		v = counterSpellShare * cfg.SpellPerMana * float64(manaValue(c.ManaCost, item.XValue))
	case isCreature(c) || isPermanentSpell(c):
		// #7072 (aura_grant.go): an Aura by what it gives its host.
		body := st.permanentValue(c) + st.auraGrantThreat(cfg, c, item)
		if cfg.PriceEdictEngines {
			// #6696 (edict_engine.go): Grave Pact by the creatures its
			// edicts take from the bot.
			body += st.edictEngineCost(c, item.Controller)
		}
		if cfg.CounterReadsYield {
			// #7204: and what its declared rows will yield the caster.
			body += st.yieldFor(cfg, c, item.Controller)
		}
		// #9128 (counter_commander_tax.go): a commander at its tax.
		body = st.counterCommanderBody(cfg, c, body)
		v = body * st.answerBoost(cfg, item.Controller)
		if cfg.PriceCounterSaves && st.lateRock(cfg, c, item.Controller) {
			v *= lateRockShare
		}
	default:
		v = counterSpellShare * cfg.SpellPerMana * float64(manaValue(c.ManaCost, item.XValue))
	}
	if !sweep && !aimed {
		// #7203 (counter_puts.go): what the spell puts on the table.
		if cfg.CounterReanimations {
			if r, ok := st.reanimatedThreat(cfg, c, item); ok {
				v = max(v, r)
			}
		}
		if cfg.CounterTeamPumps {
			if s, ok := st.pumpSwingThreat(cfg, c, item); ok {
				v += s
			}
		}
		if st.drainLoopCompletes(cfg, c, item.Controller) {
			// #8011 (drain_loop.go): the half that completes a loop.
			v = max(v, cfg.LethalClockFloor)
		}
		// #8277 (alt_win.go): Thassa's Oracle on a small library.
		v = max(v, st.altWinFloor(cfg, c, item.Controller, true))
		// #8587 (one_draw_win.go): the first half, its partner seen in hand.
		v = max(v, st.oneDrawLoopFloor(cfg, c, item.Controller, true))
	}
	if lv, _ := st.counterLifeLoss(cfg, item); lv > 0 {
		// #8141 (counter_life_loss.go): Exsanguinate for more than the
		// bot's life.
		v += lv
	}
	return v, war, true
}

// keepsCounter reports whether m is a counter kept for a spell worth it
// (Config.KeepCounterThreat): cast at an opponent's spell priced below
// KeepCounterThreat for each card the cast spends (Force of Negation's
// pitched card is a second), shared among the counters the bot can point
// at that spell and scaled by threatsToCome, while an opponent still
// holds a card. A counter that
// protects a spell of the bot's is never kept, unless that spell is worth
// less than the same bar (Config.CounterWarByStake, #8483). A kept cast is
// treated as held removal (hold_removal.go): not the window's best move.
func (p *Policy) keepsCounter(st *state, m legal.Move) bool {
	if !p.cfg.PriceCounterThreat || p.cfg.KeepCounterThreat <= 0 || m.Kind != legal.KindCast {
		return false
	}
	// #6717: an empty-handed table still draws, so the reserve holds at
	// the share one draw each is; before, it was not kept at all.
	reserve := st.threatsToCome()
	if !st.opponentsHoldCards() {
		if !p.cfg.PriceCounterSaves {
			return false
		}
		reserve = 1 / threatHand
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return false
	}
	if p.cfg.PriceCounterSaves && st.pierceNow(card, targets) {
		return false
	}
	cards := 1
	if !altCostTaps(card, cp.AlternativeCost) && !altCostBeholds(card, cp.AlternativeCost) {
		for _, id := range cp.AltCostIDs {
			if st.mine[id] != nil {
				cards++
			}
		}
	}
	// #7976 (alt_cost_sacrifice.go): Flare of Denial's sacrificed creature
	// is a card spent too, and a save it pays for is no save.
	paid := p.altSacrificed(st, card, cp)
	cards += altSacrificedCards(st, paid)
	st.altPaid = paid
	defer func() { st.altPaid = nil }()
	for _, t := range targets {
		sc := st.stack[t.ID]
		if t.Kind != "card" || sc == nil || sc.Controller == st.me {
			return false
		}
		if p.cfg.PriceCounterRelevance && st.counterIrrelevant(t.ID) {
			continue
		}
		v, war, ok := st.counterThreatOf(p.cfg, sc)
		bar := p.cfg.KeepCounterThreat * reserve * float64(cards) / float64(max(st.countersAt[t.ID], 1))
		if ok && war && p.warGuardsLethal(st, sc) {
			// #8964 (counter_war_lethal.go): it would save this
			// turn's kill.
			return false
		}
		if ok && war && st.warStakeKept(p.cfg, sc, bar) {
			// #8483 (counter_war_stake.go): the bot's spell it would
			// save is worth less than the counter kept.
			continue
		}
		if !ok || war || st.takesMyCommander(p.cfg, sc) {
			return false
		}
		if it := st.spellItemOf(sc); it != nil {
			if _, lethal := st.counterLifeLoss(p.cfg, it); lethal {
				// #8141: a counter isn't kept through the loss that
				// ends the game.
				return false
			}
		}
		if v >= bar {
			return false
		}
	}
	return true
}

// threatsToCome is the share of a kept answer's reserve that still
// applies: the live opponents' mean hand size over threatHand, capped at
// one. With full hands the threats are still to come; with empty ones an
// answer held back has nothing left to wait for.
func (st *state) threatsToCome() float64 {
	if len(st.opps) == 0 {
		return 0
	}
	hand := 0
	for _, o := range st.opps {
		hand += o.Hand
	}
	return min(1, float64(hand)/float64(len(st.opps))/threatHand)
}

// threatHand is the mean opponent hand size at which a kept answer's
// whole reserve applies.
const threatHand = 4.0

// sweepCostBy is what sweep s, cast by `caster`, costs the bot: ScoreEval
// as it stands less ScoreEval with what it removes taken off each seat's
// board. Negative when the wipe helps the bot.
func (st *state) sweepCostBy(cfg Config, s *protocol.SweepView, caster string, x int) float64 {
	if st.evals[st.me] == nil {
		return 0
	}
	after := st.sweepAfterBy(cfg, s, caster, x)
	if after == nil {
		return 0
	}
	return st.w.ScoreEval(st.evals, st.me) - st.w.ScoreEval(after, st.me)
}

// sweepAfterBy is every seat's evaluation once sweep s, cast by `caster`,
// has taken what it removes off each seat's board, or nil when it removes
// nothing.
func (st *state) sweepAfterBy(cfg Config, s *protocol.SweepView, caster string, x int) map[string]*SeatEval {
	loss := map[string]float64{}
	share := map[string]float64{}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if e := st.evals[c.Controller]; e == nil || e.Eliminated {
			continue
		}
		if t := st.sweepRemoves(c, s, caster, x); t > 0 {
			share[c.InstanceID] = t
		}
	}
	if len(share) == 0 {
		return nil
	}
	for i := range cards {
		c := &cards[i]
		t := share[c.InstanceID]
		// An Aura goes with the permanent it enchants (CR 704.5m).
		if h := st.attach.hostOf(c); h != nil && !isEquipment(c) && share[h.InstanceID] > t {
			t = share[h.InstanceID]
		}
		if t > 0 {
			loss[c.Controller] += t * st.permanentValue(c)
			if c.IsCommander && c.Controller == st.me && c.Owner == st.me {
				// The bot's own commander comes back from the command
				// zone, two mana dearer (CR 903.8): the tax is the
				// rest of what the wipe costs it.
				loss[c.Controller] += t * 2 * st.w.CommanderTax
			}
		}
	}
	// #7682 (sweep_returns.go): what it gives each of them for that.
	for id, g := range st.sweepReturns(cfg, []protocol.SweepView{*s}, func(c *protocol.CardView, s *protocol.SweepView) float64 {
		return st.sweepRemoves(c, s, caster, x)
	}) {
		loss[id] -= g.value
	}
	after := make(map[string]*SeatEval, len(st.evals))
	for id, e := range st.evals {
		if l := loss[id]; l != 0 && !e.Eliminated {
			cp := *e
			cp.Board -= l
			cp.Strength -= l
			e = &cp
		}
		after[id] = e
	}
	return after
}

// countersAt counts, for each opponent's spell on the stack, the cards
// the bot can cast at it in this window: the counters a kept counter is
// shared among.
func countersAt(in aiseat.Input, stack map[string]*protocol.CardView, me string) map[string]int {
	var out map[string]int
	seen := map[[2]string]bool{}
	for _, m := range in.Moves {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		for _, t := range cp.Targets {
			sc := stack[t.ID]
			if t.Kind != "card" || sc == nil || sc.Controller == me {
				continue
			}
			k := [2]string{t.ID, cp.InstanceID}
			if seen[k] {
				continue
			}
			seen[k] = true
			if out == nil {
				out = map[string]int{}
			}
			out[t.ID]++
		}
	}
	return out
}

// counterRefundShare is the share of SpellPerMana a mana of a
// counterspell's refund (Purpose.CounterRefundsMana) is priced at: mana
// in the bot's next main phase, colourless and gone at the end of the
// phase, worth less than the spell it would cast.
const counterRefundShare = 0.5

// counterRefundValue is what a counterspell that refunds the countered
// spell's mana value (Mana Drain, #6657) is worth beside the counter
// itself: counterRefundShare of SpellPerMana for each mana of each
// opponent's spell it targets. Mana Drain at a Wurmcoil Engine is six
// mana next turn, which plain Counterspell and Absorb are not, so the
// bot answers a threat with the counter that pays it back. Zero with
// Config.PriceCounterThreat off.
func (st *state) counterRefundValue(cfg Config, card *protocol.CardView, targets []targetRef) float64 {
	if !cfg.PriceCounterThreat || card == nil || card.Purpose == nil || !card.Purpose.CounterRefundsMana {
		return 0
	}
	var v float64
	for _, t := range targets {
		sc := st.stack[t.ID]
		if t.Kind != "card" || sc == nil || sc.Controller == st.me {
			continue
		}
		x := 0
		for i := range st.view.StackItems {
			if it := &st.view.StackItems[i]; it.SourceCardID == sc.InstanceID && it.Kind == "spell" {
				x = it.XValue
				break
			}
		}
		v += counterRefundShare * cfg.SpellPerMana * float64(manaValue(sc.ManaCost, x))
	}
	return v
}

// takesMyCommander reports whether spell c, an opponent's on the stack,
// would remove the bot's own commander: a declared sweep that takes it,
// or a target at it. A counter is never kept off such a spell (#6657):
// the commander is the deck's engine and comes back two mana dearer
// (CR 903.8), so a Damnation that takes Y'shtola is the threat the
// counter was kept for, even when it also clears small creatures for
// the opponents (judged-b1ff2c1d-1510-s3).
//
// With Config.PriceCounterSaves a target the other removal on the stack
// takes anyway (savedByNothing) is not counted: countering this spell
// does not keep the commander (#6717).
func (st *state) takesMyCommander(cfg Config, c *protocol.CardView) bool {
	var item *protocol.StackItemView
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.SourceCardID == c.InstanceID && it.Kind == "spell" {
			item = it
			break
		}
	}
	if item == nil {
		return false
	}
	mine := func(bc *protocol.CardView) bool {
		return bc != nil && bc.IsCommander && bc.Controller == st.me && bc.Owner == st.me
	}
	for _, ref := range item.Targets {
		if bc := st.bf[ref.ID]; ref.Kind == "card" && mine(bc) {
			if cfg.PriceCounterSaves && st.savedByNothing(cfg, bc, c.InstanceID) {
				continue
			}
			return true
		}
	}
	for _, p := range stackItemPurposes(c, item) {
		if p.Sweep == nil {
			continue
		}
		cards := st.view.Battlefield.Cards
		for i := range cards {
			if mine(&cards[i]) && st.sweepRemoves(&cards[i], p.Sweep, item.Controller, item.XValue) > 0 {
				return true
			}
		}
	}
	return false
}
