package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// target_purpose.go prices a target by what the spell or ability does
// TO it, when the catalog declares that (ADR 0126's amendment of
// 2026-10-08, owner answers 1 to 4 and 6).
//
// targetsValue's sign convention is "a target is hit": a player who is
// not the bot is priced as an attack, the bot itself as a penalty, and
// every opposing creature as removed. That is wrong for a spell that
// gives its target something. Prismari Command's "Target player draws
// two cards, then discards two cards" at an opponent was priced as
// burn, and at the bot as a mistake. And it is wrong for damage that
// kills nothing: 2 damage at a 2/4 was priced as removing it.
//
// A declared target entry (PurposeView.targets, keyed by the clause's
// slot) says what happens to the pick.
//
// THE GIFTS (PriceTargetPurposes, A1 and B1): cards drawn and
// discarded, tokens made, life gained and lost. Those amounts are the
// seat's strength change, priced the way purposeValue prices the same
// amounts for the bot:
//
//	x = Hand × draws − DiscardWeight × discards + TokenWeight × tokens
//	    + the strength change of the life gained and lost
//	    (+ the bot's own discard payoffs, for the bot)
//
// and the move is worth the change in ScoreEval when each target seat's
// strength moves by its x. For the bot that is +x. For an opponent it
// is −x weighed by OpponentMean and OpponentMax, which is how §4 prices
// a sweep: −1.5x at a two-seat table, less for one of three opponents.
//
// THE DAMAGE (DamageByLethality, C1 and D1):
//
//   - at a player, DamageToOpponent per point is that seat's strength
//     change, through the same weights (the bot's own life at
//     MarginalLife), and LethalBonus when the life the move takes from
//     the seat reaches its life total (CR 704.5a);
//   - at a creature, removal if the damage kills it (damageKills: CR
//     120.6, 702.2b, 702.12b, 702.16e), DamageChip of removal if it
//     survives, because marked damage is removed in cleanup (CR 514.2);
//     the bot's own creature costs its value if it dies and nothing if
//     it survives;
//   - at a planeswalker, the share of its loyalty removed (CR 120.3c),
//     all of it at or above its loyalty (CR 704.5i);
//   - at a battle, or a pick the view does not show, today's price.
//
// A pick with no entry keeps targetsValue's price exactly as before.
// Nothing is inferred.

// giftAmounts is what the priced entries give one seat.
type giftAmounts struct {
	draws, discards, tokens, lifeGain, lifeLoss, damage int
	// turns is the extra turns the seat takes (ADR 0188 Decision 10).
	turns int
	// strength is board value the seat gains outright: a gift's Fish or
	// Octopus (gift_price.go).
	strength float64
}

// givesPlayer reports whether an entry names an amount only a player
// can be given (game.TargetPurpose.HasPlayerAmount on the wire).
func givesPlayer(e *protocol.TargetPurposeView) bool {
	return e != nil && (e.Draws != 0 || e.Discards != 0 || e.Tokens != 0 || e.LifeGain != 0 || e.LifeLoss != 0 || e.ExtraTurns != 0)
}

// entryAt is the entry for clause `slot` in a statement's purpose, nil
// when it declares none.
func entryAt(p *protocol.PurposeView, slot int) *protocol.TargetPurposeView {
	if p == nil || p.Targets == nil {
		return nil
	}
	for i := range *p.Targets {
		if e := &(*p.Targets)[i]; e.Slot == slot {
			return e
		}
	}
	return nil
}

// castEntryFor is the declared entry for one pick of a cast: the chosen
// mode's statement for a modal cast (t.Mode is the occurrence in
// cp.Modes), else the claimed alternative cost's when it declares
// entries, else the card's own.
func castEntryFor(c *protocol.CardView, cp castParams, t targetRef) *protocol.TargetPurposeView {
	if c == nil {
		return nil
	}
	if c.Modes != nil && len(cp.Modes) > 0 {
		if t.Mode < 0 || t.Mode >= len(cp.Modes) {
			return nil
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(c.Modes.Options) {
			return nil
		}
		return entryAt(c.Modes.Options[opt].Purpose, t.Slot)
	}
	if t.Mode != 0 {
		return nil
	}
	if cp.AlternativeCost != "" {
		for i := range c.AlternativeCosts {
			if ac := &c.AlternativeCosts[i]; ac.Key == cp.AlternativeCost && ac.Purpose != nil && ac.Purpose.Targets != nil {
				return entryAt(ac.Purpose, t.Slot)
			}
		}
	}
	return entryAt(c.Purpose, t.Slot)
}

// rowEntryFor is the declared entry for one pick of an activated row.
func rowEntryFor(src *protocol.CardView, index int, t targetRef) *protocol.TargetPurposeView {
	if t.Mode != 0 {
		return nil
	}
	return entryAt(rowPurpose(src, index), t.Slot)
}

// entryAtX is a target entry with its X resolved (#1944): an entry
// declared DamageIsX deals the X the move announces. With pumpX
// (Config.PriceXPumps, #4976) an entry declared PumpPowerIsX or
// PumpToughnessIsX adds that X to its pump's power or toughness:
// Tyvar's Stand announced at X=3 is a +3/+3 benefit with hexproof and
// indestructible. Every other entry is returned as it is. A copy, so the
// card's own view is untouched.
//
// The X is the move's own x_value, the number the engine announces for
// the cast or activation and the effect reads back (Context.X). For
// Hatred that is also the life its additional cost pays (CR 601.2f,
// 119.4), charged by pumpXLifeCost.
func entryAtX(e *protocol.TargetPurposeView, x int, pumpX bool) *protocol.TargetPurposeView {
	if e == nil || (!e.DamageIsX && !(pumpX && declaresPumpX(e))) {
		return e
	}
	out := *e
	if e.DamageIsX {
		out.Damage = max(x, 0)
		out.DamageIsX = false
	}
	if pumpX && declaresPumpX(e) {
		pm := protocol.PumpView{}
		if e.Pump != nil {
			pm = *e.Pump
		}
		if e.PumpPowerIsX {
			pm.Power += max(x, 0)
		}
		if e.PumpToughnessIsX {
			pm.Toughness += max(x, 0)
		}
		if e.PumpToughnessIsMinusX {
			// #10157 (minus_x_pick.go): Chatterfang's +X/-X.
			pm.Toughness -= max(x, 0)
		}
		if pm.Power != 0 || pm.Toughness != 0 || e.Pump != nil {
			out.Pump = &pm
		}
		out.PumpPowerIsX, out.PumpToughnessIsX, out.PumpToughnessIsMinusX = false, false, false
	}
	return &out
}

// declaresPumpX reports whether e is a benefit whose power or toughness
// is the announced X (#4976).
func declaresPumpX(e *protocol.TargetPurposeView) bool {
	return e != nil && (e.PumpPowerIsX || e.PumpToughnessIsX || e.PumpToughnessIsMinusX)
}

// entryAtTapped is a target entry with its tap count resolved (#3961): an
// entry declared DamagePerTapped (Burn at the Stake's "three times the
// number of creatures tapped this way") deals that many times the
// creatures the cast names to its "tap any number" cost. Every other
// entry is returned as it is. A copy, so the card's own view is
// untouched. Each tap is charged in valueOfCast, so the count the policy
// takes is the one whose damage is worth its blockers.
func entryAtTapped(e *protocol.TargetPurposeView, tapped int) *protocol.TargetPurposeView {
	if e == nil || e.DamagePerTapped == 0 {
		return e
	}
	out := *e
	out.Damage = e.DamagePerTapped * max(tapped, 0)
	out.DamagePerTapped = 0
	return &out
}

// tapsNoneDeclined is what a cast that does nothing for want of a tap is
// worth: below passing, so the card is kept for a turn it can do
// something. phyrexianLifeDeclined's shape.
const tapsNoneDeclined = -1.0

// tapsNoneForDamage reports a cast whose declared purpose is only damage
// per creature tapped (#3961, Burn at the Stake) that names no creature
// to its "tap any number" cost: legal, and a card thrown away. Read off
// the card's own statement; a modal or alternative-cost statement is not
// this shape.
func tapsNoneForDamage(c *protocol.CardView, cp castParams) bool {
	if c == nil || len(cp.TeamworkIDs) > 0 || c.Purpose == nil || c.Purpose.Targets == nil {
		return false
	}
	found := false
	for _, e := range *c.Purpose.Targets {
		if e.DamagePerTapped == 0 || givesPlayer(&e) || e.Returns != nil || e.Reanimates {
			return false
		}
		found = true
	}
	return found
}

// pricedTargetsValue prices a move's targets: each pick whose declared
// entry this Config prices goes through giftsValue (a player) or
// damageCardValue (a permanent), and every other pick through
// targetsValue as before. With DamageByLethality off, an entry's damage
// keeps targetsValue's price for its pick on top of its gifts. `self`
// is the card being cast, left out of the bot's discard candidates, and
// `source` the damage's source, whose colours and deathtouch the kill
// test reads. The second result reports whether any pick was priced by
// its entry, which makes the move purpose-priced (purposeSet's
// targetsPriced). With PriceTargetPurposes off it is targetsValue.
// Either way, what a removal's declared `returns` hand the target's
// controller is taken off (NetRemoval, net_removal.go); a return alone
// does not make an opposing-target move purpose-priced. An own-target
// return replaces the generic helpful-pick price and is purpose-priced.
func (p *Policy) pricedTargetsValue(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView, self, source *protocol.CardView) (float64, bool) {
	v, priced := p.pricedTargetsGross(st, targets, entryOf, self, source)
	v -= p.removalReturnsValue(st, targets, entryOf)
	// #9512 (commander_away.go): and the turns a commander stays away.
	v += p.commanderAwayValue(st, targets, self)
	// #7977 (counter_pays_back.go): and what a counter pays the countered
	// spell's controller.
	v -= p.counterPaybackValue(st, targets, entryOf)
	// #7089 (attacker_save.go): and the lethal combat damage it stops.
	v += p.attackerRemovalSave(st, targets, entryOf, source)
	// #6917 (kill_drains.go): and what the kills' deaths drain from the
	// bot.
	killed := p.killedPicks(st, targets, entryOf, source)
	if p.cfg.ExilesSetOffNoDeaths {
		// #6767: an exile is no death.
		killed = notExiled(killed, entryOf, self)
	}
	dv, refuse := p.killDrainCost(st, killed)
	if refuse {
		return v + suicideValue, true
	}
	// #7057 (resolution_life.go): and what a gifted token's entering
	// deals the bot.
	gv, refuse := p.giftEnterDamageCost(st, targets, entryOf)
	if refuse {
		return v + suicideValue, true
	}
	dv += gv
	// #6917 (victim_dies.go): and what the kills' own deaths make.
	v -= p.victimDiesValue(st, killed)
	return v - dv, priced
}

// pricedTargetsGross is pricedTargetsValue before the returns.
func (p *Policy) pricedTargetsGross(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView, self, source *protocol.CardView) (float64, bool) {
	if !p.cfg.PriceTargetPurposes {
		return st.targetsValue(p.cfg, targets), false
	}
	lethality := p.cfg.DamageByLethality
	var rest []targetRef
	var gifts map[string]*giftAmounts
	var cards float64
	priced := false
	var noBlock []*protocol.CardView // #4977: can't-block picks, priced together
	var tapped []*protocol.CardView  // #7627: and the picks only tapped
	biter := p.biterOf(st, targets, entryOf)
	// #8308 (bites.go): the counters it gets before it bites.
	grow := p.biterCounters(biter, targets, entryOf)
	// #7086: shrinks on one creature add up (stacked_shrinks.go).
	stacked := p.stackedShrinks(st, targets, entryOf)
	var stackedDone map[string]bool
	if stacked != nil {
		stackedDone = map[string]bool{}
	}
	for _, t := range targets {
		e := entryOf(t)
		if t.Kind != "player" {
			if v, ok := p.stackedShrinkValue(st, t, e, stacked, stackedDone); ok {
				cards += v
				priced = true
				continue
			}
			// #6700: a bite's picks, by the biter's damage (bites.go).
			if biter != nil {
				if v, ok := p.biteValue(st, biter, grow, t); ok {
					cards += v
					priced = true
					continue
				}
			}
			if v, ok := p.ownRemovalReturnValue(st, t, e, self); ok {
				cards += v
				priced = true
				continue
			}
			// #8543: a return with terms (conditional_returns.go).
			if v, ok := p.returnTermsPick(st, t.ID, e); ok {
				cards += v
				priced = true
				continue
			}
			// #7901: Whip of Erebos's return for the turn, as unearth
			// is priced (reanimate_engine.go).
			if v, ok := p.reanimateForTurnValue(st, t.ID, e); ok {
				cards += v
				priced = true
				continue
			}
			// #6699: a graveyard card by what it does when it comes back
			// or is cast (returned_card.go).
			if v, ok := p.returnedCardValue(st, t.ID, e); ok {
				cards += v
				priced = true
				continue
			}
			if v, ok := p.reanimationValue(st, t.ID, e); ok {
				cards += v
				priced = true
				continue
			}
			// #7071: a card coming to the bot's hand
			// (graveyard_to_hand.go).
			if v, ok := p.graveyardToHandValue(st, t.ID, e); ok {
				cards += v
				priced = true
				continue
			}
			// #6758, #6667: a spell or an ability the row copies
			// (copy_value.go).
			if v, ok := p.copyPickValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #6764: a spell or an ability whose targets the row
			// changes (redirect_choices.go).
			if v, ok := st.redirectPickValue(p.cfg, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #4559: a graveyard card the entry exiles (mana_sink.go).
			if v, ok := p.graveyardExileValue(st, t, e, source); ok {
				cards += v
				priced = true
				continue
			}
			if lethality && e != nil && e.Damage > 0 {
				if v, ok := p.damageCardValue(st, t.ID, e.Damage, source); ok {
					cards += v
					priced = true
					continue
				}
			}
			// #4977: "can't block this turn", by the attack it opens
			// with the move's other such picks (cant_block.go).
			if c, ok := p.cantBlockPick(st, t, e); ok {
				noBlock = append(noBlock, c)
				priced = true
				continue
			}
			// #7627: a pick the clause only taps, by what the tap stops
			// with the move's other tapped picks (tap_entries.go).
			if p.tapsEntry(e) {
				c, v := p.tapEntryPick(st, t, e)
				if c != nil {
					tapped = append(tapped, c)
				}
				cards += v
				priced = true
				continue
			}
			// #7575: a token copy of a legend the bot has
			// (copy_held_legend.go).
			if v, ok := p.heldLegendCopyValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #7086: a flicker, removal only of a token
			// (flicker_picks.go).
			if v, ok := p.flickerValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #7877: a flicker that returns later, by the turns its
			// pick is gone (flicker_later.go).
			if v, ok := p.delayedFlickerValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #7025, #7118: a threaten, by the swing its pick adds
			// (threaten.go).
			if v, ok := p.threatenValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #6788: a phase-out, by the turns its pick is gone
			// (phase_out.go).
			if v, ok := p.phaseOutValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #8447: counters counted at resolution, beside whatever
			// else the entry does (counted_counters.go).
			cards += p.countedCountersValue(st, t, e)
			// #8557: -1/-1 counters, removal only when they kill
			// (lasting_shrinks.go).
			if v, ok := p.lastingShrinkValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #7635: a counter that stays and removes nothing
			// (lasting_marks.go).
			if v, ok := p.lastingMarkValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #8250: counters on its own creature, by the fight or the
			// removal they save it from (lasting_pump.go).
			if v, ok := p.lastingPumpValue(st, t, e); ok {
				cards += v
				priced = true
				continue
			}
			// #4302: a change until end of turn, by whose permanent it
			// is and what it does this turn (temporary_effect.go).
			if v, ok := p.temporaryEffectValue(st, t, e); ok {
				// #7698: an instant pump waits for the blocks
				// (instant_pump_timing.go).
				if hv, held := p.heldInstantPump(st, t, e, self, v); held {
					v = hv
				}
				cards += v
				priced = true
				continue
			}
			rest = append(rest, t)
			continue
		}
		// #9157: basic lands a player untaps (gift_to_player.go).
		if v, ok := p.untapBasicsPick(st, t, e, source); ok {
			cards += v
			priced = true
			continue
		}
		damage := lethality && e != nil && e.Damage > 0
		if !givesPlayer(e) && !damage {
			rest = append(rest, t)
			continue
		}
		if gifts == nil {
			gifts = map[string]*giftAmounts{}
		}
		g := gifts[t.ID]
		if g == nil {
			g = &giftAmounts{}
			gifts[t.ID] = g
		}
		g.draws += e.Draws
		g.discards += e.Discards
		g.tokens += e.Tokens
		g.lifeGain += e.LifeGain
		g.lifeLoss += e.LifeLoss
		g.turns += e.ExtraTurns
		if damage {
			g.damage += e.Damage
		} else if e.Damage > 0 {
			rest = append(rest, t)
		}
		priced = true
	}
	if !priced {
		return st.targetsValue(p.cfg, targets), false
	}
	cards += p.openedAttack(st, noBlock, true) // #4977
	cards += p.freeTapValue(st, tapped)        // #7627
	return st.targetsValue(p.cfg, rest) + cards + p.giftsValue(st, gifts, self), true
}

// giftsValue is the change in ScoreEval when each seat in gifts gets
// what it is given (owner answers 2 and 4): +x for the bot, the
// opposition weights' share of −x for an opponent, and LethalBonus for
// a seat the move puts at 0 life or less.
func (p *Policy) giftsValue(st *state, gifts map[string]*giftAmounts, self *protocol.CardView) float64 {
	if len(gifts) == 0 || st.evals[st.me] == nil {
		return 0
	}
	// #7617 (gift_draw_payoffs.go): what a card given to an opponent
	// sets off on that opponent's side.
	gifts = p.withDrawPayoffs(st, gifts)
	after := make(map[string]*SeatEval, len(st.evals))
	for id, e := range st.evals {
		after[id] = e
	}
	var lethal float64
	for seat, g := range gifts {
		e := st.evals[seat]
		if e == nil || e.Eliminated {
			continue
		}
		// #10290 (own_stack_seat_kill.go): the bot's own stack already
		// takes this seat's last life, so nothing more here kills it.
		doomed := seat != st.me && !st.mate(seat) && p.ownStackKillsSeat(st, seat, e.Life)
		x := st.w.Hand*float64(g.draws) - p.cfg.DiscardWeight*float64(g.discards) +
			p.cfg.TokenWeight*float64(g.tokens) + st.w.lifeChange(e, g.lifeGain-g.lifeLoss) +
			st.w.Turn*float64(g.turns) + g.strength
		if seat == st.me {
			// Mary Read's Treasure for the Island the loot pitches, as
			// purposeValue counts it for an untargeted loot.
			x += st.resolutionDiscardPayoff(p.cfg, g.discards, self)
			x -= st.w.MarginalLife(e.Life) * float64(g.damage)
		} else if st.mate(seat) {
			// #8521 (teams.go): the teammate's life is the bot's.
			x -= st.w.MarginalLife(e.Life) * float64(g.damage)
		} else {
			x -= p.cfg.DamageToOpponent * float64(g.damage)
			// #6763 (target_outcomes.go): damage at a seat in danger
			// carries targetsValue's danger premium, as an undeclared
			// pick does, so a ping goes at the seat it pushes toward
			// death rather than chipping a creature it does not kill.
			// #9869 (star_ally_face.go): not at a Star ally of
			// convenience.
			if p.cfg.PriceTargetOutcomes && g.damage > 0 && !doomed && !e.CantLoseLife && e.Life <= st.w.DangerLife && !st.starSparesFace(p.cfg, seat) {
				lethal += p.cfg.DamageToPlayer * 3
			}
		}
		// CR 704.5a: a player at 0 or less life loses. Only a move that
		// deals damage is read this way (DamageByLethality); a life loss
		// alone keeps the low-life penalty lifeChange prices.
		// #9573: off a team's one life, whichever of them it is dealt to.
		if net, dmg, first := st.giftsTake(gifts, seat); dmg > 0 && first && !doomed && !e.CantLoseLife && net >= e.Life {
			switch {
			case st.ally(seat):
				lethal -= p.cfg.LethalBonus
			case st.starSparesFace(p.cfg, seat):
				// #9869 (star_ally_face.go): a Star ally of
				// convenience's departure wins the bot nothing.
			default:
				lethal += p.cfg.LethalBonus
			}
		}
		cp := *e
		cp.Strength += x
		after[seat] = &cp
	}
	// #7681 (own_draw_triggers.go): and the bot's own triggers on the
	// cards the opponents draw.
	return st.w.ScoreEval(after, st.me) - st.w.ScoreEval(st.evals, st.me) + lethal + p.ownDrawTriggers(st, gifts)
}

// reanimationValue is a declared reanimation's price at the graveyard
// card `id` (#3161): the permanent it becomes, whoever owns the pile.
// Reanimate, Animate Dead and the rest of the family return the card
// under the caster's control (a creature's value, undiscounted: an
// expensive one is the point), so an opponent's graveyard is worth as
// much as the bot's own. False for a pick it does not price: no
// declared reanimation, or a card the view does not show in a
// graveyard; targetsValue prices those as before.
func (p *Policy) reanimationValue(st *state, id string, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceReanimation || e == nil || !e.Reanimates {
		return 0, false
	}
	c := st.graveyard[id]
	if c == nil {
		return 0, false
	}
	if p.cfg.ReanimateLeavesWithOwner && p.ownerDiesThisTurn(st, c) {
		// #7022 (owner_leaves.go): it leaves the game with its owner.
		return 0, true
	}
	if isCreature(c) {
		// #7071 (reanimate_blocker.go): the only blocker for a lethal
		// commander.
		return st.w.CreatureValue(c) + p.reanimatedBlockerValue(st, c), true
	}
	return st.w.permanentValue(c), true
}

// damageCardValue is a declared damage entry's price at permanent `id`
// (C1, owner answers 3 and 6). False for a pick it does not price: one
// the view does not show on the battlefield, a battle, or a permanent
// damage is not dealt to; targetsValue prices those as before.
func (p *Policy) damageCardValue(st *state, id string, dmg int, source *protocol.CardView) (float64, bool) {
	c := st.bf[id]
	if c == nil {
		return 0, false
	}
	// #6924, #7840; data119 (team_losses.go): and the teammate's.
	mine := st.countsAsMine(c) || p.teamLossCard(st, c)
	dmg = st.pickDamageFrom(st.me, source, c, dmg) // #9175, #10289 (doubled_pick.go)
	dealt := dmg                                   // before what the stack adds
	switch {
	case isCreature(c):
		value := st.w.CreatureValue(c)
		if p.cfg.PriceStackDoom && !mine {
			// Removal on top of removal (stack_doom.go): what the stack
			// already kills is worth nothing more, and damage already on
			// its way counts toward this pick's kill.
			if st.doomedOnStack(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack) {
				return 0, true
			}
			if p.cfg.PriceCombatDoom && st.combatDoomedAtNothing(c, p.cfg.CombatDoomFreesAttackers) {
				// #7099 (combat_doom.go): this combat already kills it.
				return 0, true
			}
			if h, ok := st.stackHarmTo(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack); ok {
				dmg += h.damage
			}
		}
		if p.cfg.SweepFinishesDamage && !mine {
			// judged58 (sweep_finish.go): a sweep on the stack.
			after, sweepDmg, ok := st.stackSweepLeaves(c)
			if ok && after == nil {
				return 0, true
			}
			if ok {
				c, dmg = after, dmg+sweepDmg
			}
		}
		if damageKills(source, c, dmg) {
			if mine {
				return -value, true
			}
			// #2679: a commander comes back from the command zone, unless
			// its next hit kills the bot (removal_threat.go, #6660).
			// #6658, #6719: the board an engine grows (engine_growth.go).
			// #7214 (lord_anthem.go): what a lord's anthem gives.
			// #8055 (duel_dork_kill.go): a duel opponent's opening mana.
			// #8307 (held_steals.go): the bot's own card a Sower holds.
			// #8665 (death_returns.go): a share of one that comes back,
			// #8667 (kill_shields.go) or that a shield keeps.
			kill := st.threatRemovalValue(p.cfg, c, value+st.engineGrowth(p.cfg, c)+st.anthemLoss(p.cfg, c)+st.duelOpeningDorkTempo(p.cfg, c))
			return killKeptValue(p.cfg, c, kill) + st.heldReturnValue(p.cfg, c) - st.heldOwnLoss(p.cfg, c), true
		}
		if mine {
			return 0, true
		}
		if p.feedsDamagedPayoff(c, source, dealt) {
			return -damagedPayoffCost, true
		}
		return p.cfg.DamageChip * value * p.cfg.RemovalConfidence * st.removalBoost(p.cfg, c), true
	case isType(c, "planeswalker"):
		share := 0.0
		// #7025 (spread_triggers.go): damage already on its way that
		// takes every counter leaves nothing for this pick.
		if p.cfg.SpreadTriggerPicks && !mine {
			if h, ok := st.stackHarmTo(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack); ok && (h.exiled || h.removed || h.damage >= c.Counters["loyalty"]) {
				return 0, true
			}
		}
		if !protectedFrom(c, source) {
			if loyalty := c.Counters["loyalty"]; loyalty <= dmg {
				share = 1
			} else {
				share = float64(dmg) / float64(loyalty)
			}
		}
		value := st.permanentValue(c)
		if mine {
			return -share * value, true
		}
		if share >= 1 && !p.cfg.DamageKillsWalker {
			// #2679: a commander comes back from the command zone.
			// #7296 (Config.DamageKillsWalker): not a planeswalker, which
			// comes back only by a recast and loses the activations it
			// would make meanwhile, so a kill is worth the whole walker.
			value = st.commanderRemovalValue(p.cfg, c, value)
		}
		return share * value * p.cfg.RemovalConfidence * st.removalBoost(p.cfg, c), true
	}
	return 0, false
}

// lifeChange is the change in a seat's Strength when its life moves by
// d: the linear term and the low-life penalty, clamped at 0 life for a
// seat that can't lose to it, exactly as Evaluate computes Strength.
func (w Weights) lifeChange(e *SeatEval, d int) float64 {
	if d == 0 {
		return 0
	}
	at := func(life int) float64 {
		danger := life
		if e.CantLoseLife && danger < 0 {
			danger = 0
		}
		return w.Life*float64(life) - w.lifeDanger(danger)
	}
	return at(e.Life+d) - at(e.Life)
}
