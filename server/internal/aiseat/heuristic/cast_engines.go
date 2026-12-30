package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cast_engines.go is #6696's Config.PriceCastEngines: a permanent with a
// "whenever you cast a <kind> spell" row goes down before the spells
// that set it off, and each such spell is worth what the row gives.
//
// In judged-8aa5d3bb-658-s2 the bot had eight mana, Sai, Master
// Thopterist on the battlefield, and Vedalken Archmage ("Whenever you
// cast an artifact spell, draw a card"), Jhoira's Familiar and Mulldrifter
// in hand. It cast Mulldrifter: the Archmage was priced as a bare 0/2
// (+1.14), and neither the card the Familiar would draw nor Sai's Thopter
// was counted. The Archmage and then the Familiar is a card, a Thopter
// and two bodies for the same turn.
//
// The rows declare Fires you_cast with the kind of spell (cast_spells)
// and what one firing gives, as a Class's level does (#7080,
// class_level_casts.go). With the switch:
//
//   - a cast is worth one firing of each such row the bot already
//     controls that it sets off. An instant or a card with flash gets no
//     credit: it sets the row off just the same later, so the row is no
//     reason to cast it now;
//   - a set of the turn plan (ADR 0136 §3) holding an engine and spells it
//     fires on is worth one firing for each of them cast after it, and
//     the engine goes first in §4's order when the mana allows it.
//
// Only this turn's casts count. An engine priced by the whole hand went
// down over the better play in the strength suite: Monastery Mentor over
// Adeline on turn 3 for tokens two turns away (judged-fc0563dd-338-s0).

// castEngineRowValue is one you_cast row of a plan candidate: the spells
// it fires on and what one firing gives.
type castEngineRowValue struct {
	kind string
	// sub is the row's FiresSubtype (#8385, subtype_triggers.go).
	sub  string
	once float64
}

// matches reports whether casting c sets the row off.
func (r castEngineRowValue) matches(c *protocol.CardView) bool {
	return castKindMatches(c, r.kind) && spellOfFiresSubtype(c, r.sub)
}

// castFiring is what one firing of a you_cast row gives.
func (st *state) castFiring(cfg Config, pp *protocol.PurposeView) float64 {
	once := st.firingValue(cfg, pp) + st.declaredTokenBodies(cfg, pp) + st.teamCountersFiring(pp)
	if body := tokenBody(pp); body != nil && len(body.Abilities) > 0 {
		// Its keywords, which declaredTokenBodies does not read: Sai's
		// Thopter flies.
		once += st.w.Keyword * keywordBonus(body) * float64(pp.CreatureTokens)
	}
	if pp.Manifests > 0 {
		// #7331: each manifested card is a vanilla 2/2 (CR 701.40a).
		body := protocol.CardView{Power: 2, Toughness: 2, FaceDown: true, Controller: st.me}
		once += float64(pp.Manifests) * st.w.CreatureValue(&body)
	}
	return once + classImpulseShare*st.w.Hand*float64(pp.Impulse)
}

// castEngineRow reports whether r is a you_cast row the switch reads.
func castEngineRow(r *protocol.AbilityRowView) bool {
	return r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "you_cast"
}

// castPayoffs is what casting c sets off on the bot's own battlefield.
func (st *state) castPayoffs(cfg Config, c *protocol.CardView) float64 {
	// #10226 (own_cast_draws.go): a cast whose own draw triggers deck the
	// bot loses the game, whatever else it sets off.
	if st.castDecksOwnLibrary(cfg, c) {
		return suicideValue
	}
	if !cfg.PriceCastEngines || c == nil || isLand(c) || isType(c, "instant") || hasKeyword(c, "flash") {
		return 0
	}
	var v float64
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; castEngineRow(r) && rowSpellMatches(c, r.Purpose) {
				v += st.castFiring(cfg, r.Purpose)
			}
		}
	}
	return v
}

// planCastEngineClass is before every class of ADR 0136 §4.
const planCastEngineClass = -1

// orderCastEnginesFirst reads each candidate's you_cast rows
// (castEngines) and moves one that another candidate sets off to the
// front of the plan's order. baseClass keeps its old place, the order a
// set falls back to when the engine first cannot be paid for.
func (p *Policy) orderCastEnginesFirst(st *state, cands []*planCandidate) {
	if !p.cfg.PriceCastEngines {
		return
	}
	for _, e := range cands {
		if e.instant || isLand(e.card) || !isPermanentSpell(e.card) && !isCreature(e.card) {
			continue
		}
		e.castEngines = nil
		for i := range e.card.AbilityRows {
			r := &e.card.AbilityRows[i]
			if !castEngineRow(r) {
				continue
			}
			row := castEngineRowValue{kind: r.Purpose.CastSpells, sub: r.Purpose.FiresSubtype, once: st.castFiring(p.cfg, r.Purpose)}
			if row.once <= 0 {
				continue
			}
			e.castEngines = append(e.castEngines, row)
			for _, o := range cands {
				if o != e && !o.instant && row.matches(o.card) {
					e.class = planCastEngineClass
				}
			}
		}
	}
}

// castEngineLift is what the engines in mask draw or make off the
// members cast after them this turn, in order.
func castEngineLift(cands []*planCandidate, order []int, mask uint) float64 {
	var v float64
	for k, i := range order {
		if mask&(1<<i) == 0 || len(cands[i].castEngines) == 0 {
			continue
		}
		for _, j := range order[k+1:] {
			o := cands[j]
			if mask&(1<<j) == 0 || o.instant || o.card == nil {
				continue
			}
			for _, row := range cands[i].castEngines {
				if row.matches(o.card) {
					v += row.once
				}
			}
		}
	}
	return v
}
