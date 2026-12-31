package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// bounce_price.go is Config.PriceBounceTempo (#9464, #9477): returning an
// opponent's nontoken permanent to its owner's hand is worth what its
// controller loses, not the whole permanent.
//
// cardTargetValue priced every opposing pick as removed for good, so Into
// the Roil at a 5/5 was worth exactly what Murder was, and Jace, the Mind
// Sculptor's −1 went at a 22/22 Ulvenwald Hydra its controller cast again
// the next turn for six of its 22 lands, over an 18/18 Steelbane Hydra
// that was all counters (seed 13570700).
//
// The pick's removal price is scaled by the share of the permanent its
// controller loses:
//
//	(gone + missed + recast × (value − gone)) ÷ value, at most 1
//
//   - gone is what does not come back with it: its counters, its
//     controller's Auras on it, and the mana to equip that seat's Equipment
//     again.
//   - missed is the one turn of attacks a creature misses, because it comes
//     back summoning sick: its power at DamageToOpponent, the price
//     net_removal.go gives a commander's turn away.
//   - recast is the share of that seat's next turn the recast takes: its
//     mana value over the mana the seat's other permanents make, plus one
//     for a land drop. A creature that costs all of a turn's mana costs its
//     controller the turn it was first cast in, and keeps its removal price.
//
// Not read: the target prompt of a modal trigger (Hullbreaker Horror) does
// not carry its chosen bullet's purpose, so its pick keeps the removal
// price, though the bullet itself is chosen at this one.
//
// A creature in combat adds CombatGrant, as a phase-out does, because it
// leaves the combat. An enters trigger the permanent gets again is then
// subtracted, on the removal's scale like a declared return
// (net_removal.go). The price is never above the removal price, and is
// below zero for a creature whose trigger is worth more than the turn.
//
// These keep the removal price:
//
//   - a token, which ceases to exist in a hand;
//   - a permanent its controller doesn't own, which goes back to another
//     player;
//   - a land: replaying it takes the turn's land drop, as a new land would;
//   - a permanent with no mana cost to read, which may not be castable;
//   - a permanent the removal price holds up for what it does before its
//     controller could recast it: an attacker in a combat that kills the
//     bot, a commander that kills it on its next hit,
//     half of a drain loop, or a clock at one of the LethalClockFloor
//     floors. A bounce stops those for the turn that matters.
//
// An opposing commander goes to its owner's hand or, if the owner likes,
// to the command zone. The owner takes the hand and casts it for its mana
// value with no tax, so the share above applies to its whole value; #2679's
// cap (the tax and a turn) still holds it from above.
//
// Which pick is a bounce is declared: RemovesByBounce on the spell, its
// chosen mode, the activated row or the triggered row the pick belongs to,
// for a pick whose own target entry says nothing else happens to it. The
// removal price is read in many places while a move is priced, so the picks
// are marked for that long (state.bounced) and cardTargetValue reads the
// mark: what a later term takes back from a pick is what the pick was given.

// markBounces marks each of targets whose statement declares a bounce, for
// the move being priced, and returns the undo.
func (st *state) markBounces(cfg Config, targets []targetRef, purposeOf func(targetRef) *protocol.PurposeView) func() {
	if !cfg.PriceBounceTempo {
		return func() {}
	}
	was := st.bounced
	st.bounced = nil
	for _, t := range targets {
		if t.Kind != "card" {
			continue
		}
		pv := purposeOf(t)
		if pv == nil || !pv.RemovesByBounce || !plainPick(entryAt(pv, t.Slot)) {
			continue
		}
		if st.bounced == nil {
			st.bounced = map[string]bool{}
		}
		st.bounced[t.ID] = true
	}
	return func() { st.bounced = was }
}

// cardRefs is ids as picks of target clause slot.
func cardRefs(ids []string, slot int) []targetRef {
	out := make([]targetRef, len(ids))
	for i, id := range ids {
		out[i] = targetRef{Kind: "card", ID: id, Slot: slot}
	}
	return out
}

// markRowBounces is markBounces for an activation: a permanent's row, or a
// row of a card in the bot's hand (Otawara, Soaring City's channel).
func (p *Policy) markRowBounces(st *state, ap activateParams) func() {
	src := st.bf[ap.SourceCardID]
	if src == nil {
		src = st.handCard(ap.SourceCardID)
	}
	return st.markBounces(p.cfg, ap.Targets, func(t targetRef) *protocol.PurposeView {
		row := rowAt(src, ap.AbilityIndex)
		if row == nil && src != nil {
			for i := range src.ZoneAbilities {
				if src.ZoneAbilities[i].Index == ap.AbilityIndex {
					row = &src.ZoneAbilities[i]
				}
			}
		}
		return rowPickPurpose(row, ap, t)
	})
}

// rowPickPurpose is the purpose of the statement pick t of an activation of
// row belongs to: its chosen mode's, else the row's. Nil without a row.
func rowPickPurpose(row *protocol.ActivatedAbilityView, ap activateParams, t targetRef) *protocol.PurposeView {
	if row == nil {
		return nil
	}
	if row.Modes != nil && len(ap.Modes) > 0 {
		if t.Mode < 0 || t.Mode >= len(ap.Modes) || ap.Modes[t.Mode] < 0 || ap.Modes[t.Mode] >= len(row.Modes.Options) {
			return nil
		}
		return row.Modes.Options[ap.Modes[t.Mode]].Purpose
	}
	return row.Purpose
}

// markTriggerBounces is markBounces for the target prompt of the bot's own
// trigger.
func (p *Policy) markTriggerBounces(st *state, ch *protocol.PendingChoiceView, targets []targetRef) func() {
	pv := p.bouncingRow(st, ch)
	return st.markBounces(p.cfg, targets, func(targetRef) *protocol.PurposeView { return pv })
}

// bouncingRow is the purpose of the triggered row prompt ch asks for a
// target of, when it declares a bounce: the row the prompt's key names, or
// its source's only targeting trigger.
func (p *Policy) bouncingRow(st *state, ch *protocol.PendingChoiceView) *protocol.PurposeView {
	if ch == nil || ch.PickTarget == nil || ch.PickTarget.ChosenFor != "" && ch.PickTarget.ChosenFor != st.me {
		return nil
	}
	src := st.bf[ch.Source]
	if src == nil {
		src = st.departedSource(p.cfg, ch.Source)
	}
	if src == nil {
		src = st.stack[ch.Source]
	}
	if src == nil || src.Controller != "" && src.Controller != st.me {
		return nil
	}
	var only *protocol.AbilityRowView
	bounces := 0
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || !r.Purpose.RemovesByBounce {
			continue
		}
		if keyNamesRow(ch.SharedTargetKey, r.Label) {
			return r.Purpose
		}
		only = r
		bounces++
	}
	if bounces != 1 || ch.SharedTargetKey != "" && len(triggeredRows(src)) > 1 {
		return nil
	}
	return only.Purpose
}

// triggeredRows is c's triggered rows.
func triggeredRows(c *protocol.CardView) []*protocol.AbilityRowView {
	var out []*protocol.AbilityRowView
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" {
			out = append(out, r)
		}
	}
	return out
}

// bouncedTargetValue is cardTargetValue for a marked pick: the bounce price
// of opposing permanent id, or its removal price where that is kept.
func (st *state) bouncedTargetValue(cfg Config, id string) float64 {
	was := st.bounced
	st.bounced = nil
	defer func() { st.bounced = was }()

	// #9690 (pending_answers.go): a teammate's Aura spell loses its host.
	return st.bouncePrice(cfg, id) - st.mateAuraWorth(cfg, st.bf[id])
}

// bouncePrice is bouncedTargetValue's price, read with no pick marked.
func (st *state) bouncePrice(cfg Config, id string) float64 {
	removal := st.cardTargetValue(cfg, id)
	c := st.bf[id]
	if v, ok := st.ownBouncePick(cfg, c); ok {
		// data192 (own_bounce_pick.go): the bot's own pick.
		return v
	}
	if removal <= 0 || c == nil || c.Controller == st.me || st.mateCard(c) || st.countsAsMine(c) || c.IsToken || c.Owner != c.Controller || isLand(c) {
		return removal
	}
	mv, ok := recastMana(c)
	if !ok || st.bounceStopsAClock(cfg, c, removal) {
		return removal
	}
	share, ok := st.bouncedShare(cfg, c, mv)
	if !ok {
		return removal
	}
	uncapped := removal
	if c.IsCommander {
		// The whole of what it is worth: the owner pays no tax from hand.
		open := cfg
		open.NetRemoval = false
		uncapped = max(removal, st.cardTargetValue(open, id))
	}
	v := share * uncapped
	if inCombatNow(st, c) {
		v += cfg.CombatGrant
	}
	return min(v, removal) - st.entersAgain(cfg, c)*cfg.RemovalConfidence*st.removalBoost(cfg, c)
}

// bouncedShare is the share of opposing permanent c its controller loses
// when it is returned to hand and costs mv to cast again. False when c has
// no value to take a share of.
func (st *state) bouncedShare(cfg Config, c *protocol.CardView, mv int) (float64, bool) {
	value := st.permanentValue(c)
	if value <= 0 {
		return 0, false
	}
	gone, missed := 0.0, 0.0
	if isCreature(c) {
		fresh := copyBody(c)
		fresh.Tapped, fresh.SummoningSick = c.Tapped, c.SummoningSick
		gone = value - st.w.CreatureValue(&fresh)
		missed = cfg.DamageToOpponent * float64(max(c.Power, 0))
	}
	for _, a := range st.attachedTo(c) {
		switch {
		case a.Controller != c.Controller:
		case isType(a, "aura"):
			gone += st.w.permanentValue(a)
		case isType(a, "equipment"):
			gone += cfg.SpellPerMana * float64(equipMana(a))
		}
	}
	mana := st.manaSourcesOf(c.Controller) - repeatableMana(c) + 1
	recast := min(float64(mv)/float64(max(mana, 1)), 1)
	return min((gone+missed+recast*max(value-gone, 0))/value, 1), true
}

// bounceStopsAClock reports whether opposing permanent c's removal price is
// held up by what it does before its controller could cast it again.
func (st *state) bounceStopsAClock(cfg Config, c *protocol.CardView, removal float64) bool {
	if st.commanderLethalNext(cfg, c) || st.lockedTurnKiller(cfg, c) || st.drainLoopPiece(cfg, c) {
		return true
	}
	if st.atUs(c.AttackingTarget) && st.combatKills(nil, 0) {
		return true
	}
	open := cfg
	open.LethalClockFloor = 0
	return st.cardTargetValue(open, c.InstanceID) < removal
}

// recastMana is the mana value permanent c is cast again for, X counted as
// 0. False when the view shows no cost: a back face, or a card with none.
func recastMana(c *protocol.CardView) (int, bool) {
	if c.ManaCost == "" {
		return 0, false
	}
	return manaValue(c.ManaCost, 0), true
}

// equipMana is the mana to attach Equipment e again, at least 1.
func equipMana(e *protocol.CardView) int {
	if e.Purpose == nil || e.Purpose.EquipCost == "" {
		return 1
	}
	return max(manaValue(e.Purpose.EquipCost, 0), 1)
}

// entersAgain is what permanent c's own enters triggers give its controller
// when it is cast again: the cards, lands and tokens its purpose declares,
// or a card's worth for a trigger that declares none of them.
func (st *state) entersAgain(cfg Config, c *protocol.CardView) float64 {
	enters := false
	for _, r := range triggeredRows(c) {
		enters = enters || r.Enters || r.OwnEntry
	}
	if !enters {
		return 0
	}
	v := 0.0
	if p := c.Purpose; p != nil {
		v = st.w.Hand*float64(p.Draws+p.Tutors) + st.w.ManaSource*float64(p.Lands) + cfg.TokenWeight*float64(p.Tokens)
	}
	if v <= 0 {
		return st.w.Hand
	}
	return v
}
