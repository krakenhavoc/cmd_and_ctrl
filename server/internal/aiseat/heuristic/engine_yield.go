package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// engine_yield.go — #6595, the second slice: an engine permanent's cast
// is worth what it will yield over the bot's next turns.
//
// Branching Evolution, Sanguine Bond, Smothering Tithe, Thopter Spy
// Network, Tribute to the World Tree and Rhythm of the Wild were never
// cast in 30 logged games. Each was priced as a bare permanent (0.80 to
// 2.00) and lost every window to a land or a creature, because nothing
// on the wire said what the permanent produces or how often. The catalog
// now declares it (ADR 0241):
//
//   - a triggered row's `fires` says how often it fires (each of its
//     controller's upkeeps, each card an opponent draws, each player its
//     creatures deal combat damage to, each creature that enters under
//     its control, each life-gain event), and the row's other amounts
//     say what ONE firing does;
//   - a creature_enters row may put `entering_counters` on the creature,
//     split from its draws by `draws_at_power` (Tribute);
//   - a life_gain row may make its target opponent lose that much life
//     (`lose_life_that_much`, Sanguine Bond);
//   - a card may double the +1/+1 counters put on its controller's
//     creatures (`doubles_plus_one_counters`, Branching Evolution,
//     Doubling Season) or give each nontoken creature its controller
//     casts more of them (`creature_entry_counters`, Rhythm of the
//     Wild's riot).
//
// engineYieldValue adds, to such a permanent's cast price, what one
// firing does times the firings the bot expects from now to the end of
// its engineTurns-th turn after this one, as landfallCastValue does for
// landfall. The events are counted from the view, cautiously: one
// creature spell cast a turn (the cheapest in hand), creatures that deal
// combat damage on half of the bot's turns, one draw a turn for each
// live opponent. One firing is priced in landfall.go's units.

// engineTurns is how many of the bot's turns after this one the yield
// counts, landfall's window.
const engineTurns = landfallCastTurns

// engineCombatShare is the share of the bot's turns on which its
// creatures are expected to deal combat damage to a player.
const engineCombatShare = 0.5

// engineCreatureCastsPerTurn is how many creature spells the bot is
// expected to cast in each of its turns.
const engineCreatureCastsPerTurn = 1

// engineXCounters is what an X in a creature's own entry counters is
// taken to be before the X is announced.
const engineXCounters = 2

// engineYieldValue is what casting permanent c adds through its declared
// yield: its firing rows, its counter doubling and its creature entry
// counters. Zero for a card that declares none, and when the Config does
// not price it.
func (p *Policy) engineYieldValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceEngineYield || st.view == nil || st.seat == nil || c == nil || c.Unimplemented ||
		isLand(c) || !(isCreature(c) || isPermanentSpell(c)) {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires == "" {
			continue
		}
		v += st.firingRowYield(p.cfg, c, r.Purpose)
	}
	// #6610, #6595: a death drain's yield over the deaths expected
	// (death_drain.go).
	v += st.deathDrainYield(p.cfg, c)
	// #8393: the cards it lets the bot play from the top of its library
	// (top_of_library_play.go).
	v += st.topOfLibraryPlayYield(p.cfg, c)
	// #6699: and an outlet's, by the payoffs it feeds (outlet_payoffs.go).
	v += p.outletFeedsValue(st, c)
	// #9281: and an edict engine's, by the creatures its deaths take
	// (own_edict_engine.go).
	v += p.ownEdictEngineValue(st, c)
	if c.Purpose != nil {
		casts := st.expectedCreatureCasts(c)
		counter := st.w.Power + st.w.Toughness
		if n := c.Purpose.CreatureEntryCounters; n > 0 {
			v += float64(n*len(casts)) * counter * float64(st.counterMultiplier())
		}
		if c.Purpose.DoublesPlusOneCounters {
			v += st.expectedPlusOneCounters(casts) * counter
		}
		// #7654 (token_doubling.go): Parallel Lives.
		v += st.tokenDoublingYield(p.cfg, c)
	}
	return max(v, 0)
}

// firingRowYield is what one firing row of card c (being cast) yields
// over the window.
func (st *state) firingRowYield(cfg Config, c *protocol.CardView, pp *protocol.PurposeView) float64 {
	if pp.DrawerAnyPlayer {
		return 0 // #6610: it takes life from its controller too; unpriced
	}
	once := st.firingValue(cfg, pp)
	if pp.PerOpponent {
		// #6659: one firing repeats for each opponent (Adeline's Humans).
		once *= float64(len(st.opps))
	}
	switch pp.Fires {
	case "your_upkeep":
		// #8168 (upkeep_row_life.go): less the life it costs.
		return st.upkeepRowYield(cfg, pp, once, st.me)
	case "your_end_step":
		// #8070 (end_step_tokens.go): Demonic Covenant's 5/5 flier;
		// #8388 (end_step_discover.go): Chimil's discover 5.
		// #7916: Whisperwood Elemental's manifest.
		return st.endStepTokensYield(cfg, pp, once) + st.endStepDiscoverYield(cfg, pp) + st.endStepFaceDownYield(cfg, pp)
	case "your_first_main":
		// #7654 (first_main_rows.go): Black Market Connections.
		return st.firstMainYield(cfg, pp, once, st.me)
	case "opponent_draw":
		return once * float64(len(st.opps)*engineTurns)
	case "combat_damage_to_player":
		if !st.hasAttackers(c) {
			return 0
		}
		return once * engineTurns * engineCombatShare
	case "you_attack", "you_attack_player":
		// #7638: a row with a condition needs a creature that meets it,
		// and is counted at one player a combat (attack_row_conditions.go).
		if conditionalAttackRow(pp) && !st.conditionalRowReady(cfg, pp, st.me, c) {
			return 0
		}
		// #6659: it fires when the bot attacks with anything, so it
		// needs a creature to attack with; a creature card brings its
		// own. Priced on the share of turns its creatures deal combat
		// damage, the nearest declared measure of how often it attacks.
		if !isCreature(c) && !st.hasAttackers(c) {
			return 0
		}
		return once * engineTurns * engineCombatShare
	case "creature_enters":
		var v float64
		mult := float64(st.counterMultiplier())
		for _, e := range st.expectedCreatureCasts(c) {
			counters := float64(pp.EnteringCounters) * mult * (st.w.Power + st.w.Toughness)
			switch {
			case pp.DrawsAtPower <= 0:
				v += once + counters
			case e.Power >= pp.DrawsAtPower:
				v += st.w.Hand * float64(pp.Draws)
			default:
				v += counters
			}
		}
		return v
	case "creature_attacks":
		// #8385 (subtype_triggers.go): Sanctum Seeker's Vampires.
		return st.subtypeAttackYield(cfg, c, pp, once)
	case "opponent_cast":
		// #6719 (draw_engines.go): Rhystic Study.
		return st.opponentCastYield(cfg, once, len(st.opps))
	case "life_gain":
		if st.lifeGainLocked(cfg) {
			// #7708: it can't fire while the bot can't gain life
			// (life_gain_lock.go).
			return 0
		}
		events, life := st.expectedLifeGain(c)
		// #6595: the life the bot's death drains gain (death_drain.go).
		de, dl := st.deathLifeGain(cfg, c)
		events, life = events+de, life+dl
		// #7080: the Foods it can eat (food_life.go).
		fe, fl := st.foodLifeGain(cfg)
		events, life = events+fe, life+fl
		// #7080: "for the first time each turn" fires once a turn at
		// most (class_level.go).
		if pp.OncePerTurn && events > engineTurns {
			events = engineTurns
		}
		v := once * events
		if pp.LoseLifeThatMuch && len(st.opps) > 0 {
			v += cfg.DamageToOpponent * life
		}
		return v
	}
	return 0
}

// firingValue prices what one firing of a row does, in landfall.go's
// units, plus the creature-enter payoffs its creature tokens pay. Draws
// split by power are priced by firingRowYield instead.
func (st *state) firingValue(cfg Config, pp *protocol.PurposeView) float64 {
	l := protocol.LandfallPayoffView{
		LifeGain: pp.LifeGain, Tokens: pp.Tokens, Energy: pp.Energy,
		DamageEachOpponent: pp.DamageEachOpponent,
	}
	if pp.DrawsAtPower <= 0 {
		l.Draws = pp.Draws
	}
	v := st.landfallRowValue(cfg, &l)
	// #6626: the opponent whose draw fired it loses life (Sheoldred).
	v += cfg.DamageToOpponent * float64(pp.DrawerLosesLife)
	if pp.CreatureTokens > 0 {
		v += float64(pp.CreatureTokens) * st.creatureEnterPayoff(cfg)
	}
	// #7916 (face_down_body.go): the face-down 2/2s it puts down.
	return v + st.faceDownFiring(cfg, pp)
}

// hasAttackers reports whether the bot has, or card c will make, a
// creature to deal combat damage with.
func (st *state) hasAttackers(c *protocol.CardView) bool {
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isCreature(b) {
			return true
		}
	}
	for i := range c.AbilityRows {
		if pp := c.AbilityRows[i].Purpose; pp != nil && pp.CreatureTokens > 0 {
			return true
		}
	}
	return false
}

// expectedCreatureCasts is the creature cards in the bot's hand, other
// than self, it is expected to cast over the window: the cheapest
// engineCreatureCastsPerTurn a turn.
func (st *state) expectedCreatureCasts(self *protocol.CardView) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.seat.Hand.Cards {
		if c := &st.seat.Hand.Cards[i]; c.InstanceID != self.InstanceID && isCreature(c) && !isLand(c) {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b *protocol.CardView) int {
		return manaValue(a.ManaCost, 0) - manaValue(b.ManaCost, 0)
	})
	return out[:min(len(out), engineCreatureCastsPerTurn*engineTurns)]
}

// counterMultiplier is what each +1/+1 counter put on one of the bot's
// creatures becomes with the doublers it controls: 2 for each.
func (st *state) counterMultiplier() int {
	m := 1
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.Purpose != nil && b.Purpose.DoublesPlusOneCounters && m < 8 {
			m *= 2
		}
	}
	return m
}

// expectedPlusOneCounters is the +1/+1 counters the bot expects to put
// on its creatures over the window, before any doubling: each expected
// creature cast's own entry counters, the entry counters its board gives
// it, and the counters its board's creature_enters rows put on it.
func (st *state) expectedPlusOneCounters(casts []*protocol.CardView) float64 {
	entry := 0
	var rows []*protocol.PurposeView
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		if b.Purpose != nil {
			entry += b.Purpose.CreatureEntryCounters
		}
		for i := range b.AbilityRows {
			if pp := b.AbilityRows[i].Purpose; b.AbilityRows[i].Kind == "triggered" && pp != nil &&
				pp.Fires == "creature_enters" && pp.EnteringCounters > 0 {
				rows = append(rows, pp)
			}
		}
	}
	n := 0
	for _, c := range casts {
		n += entry
		if c.Purpose != nil && c.Purpose.EntryCounters != nil {
			for _, e := range *c.Purpose.EntryCounters {
				if e.Kind != "+1/+1" {
					continue
				}
				if e.AmountIsX {
					n += engineXCounters
				} else {
					n += e.Amount
				}
			}
		}
		for _, pp := range rows {
			if pp.DrawsAtPower <= 0 || c.Power < pp.DrawsAtPower {
				n += pp.EnteringCounters
			}
		}
	}
	return float64(n)
}

// expectedLifeGain is the life-gain events and the life the bot expects
// over the window, with card c cast: each lifelink creature it controls
// connecting on engineCombatShare of its turns, and the life its own
// declared firing, landfall and creature-enter rows gain (c's among
// them).
func (st *state) expectedLifeGain(c *protocol.CardView) (events, life float64) {
	add := func(n, amount float64) {
		if n > 0 && amount > 0 {
			events += n
			life += n * amount
		}
	}
	casts := float64(len(st.expectedCreatureCasts(c)))
	lands := st.expectedLandfalls(c)
	rows := func(src *protocol.CardView) {
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil {
				continue
			}
			switch {
			case pp.Fires == "your_upkeep":
				add(engineTurns, float64(pp.LifeGain))
			case pp.Fires == "opponent_draw":
				add(float64(len(st.opps)*engineTurns), float64(pp.LifeGain))
			case pp.Fires == "creature_enters":
				add(casts, float64(pp.LifeGain))
			case pp.LandfallPayoff != nil:
				add(lands, float64(pp.LandfallPayoff.LifeGain))
			case untypedEnterPayoff(pp) != nil:
				add(casts, float64(pp.CreatureEnterPayoff.LifeGain))
			}
		}
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		rows(b)
		if isCreature(b) && hasKeyword(b, "lifelink") {
			add(engineTurns*engineCombatShare, float64(combatPower(b)))
		}
	}
	rows(c)
	return events, life
}
