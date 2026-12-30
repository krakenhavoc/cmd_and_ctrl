package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// recurred_sacrifice.go is Config.SacrificesRecur (#7150): a creature the
// bot's own end step brings back is nearly free to sacrifice.
//
// free_activation.go (#7120) took the one shape its window had: a TAPPED
// creature, to an outlet that grows, with Meren of Clan Nel Toth
// returning it to the battlefield. Three more windows passed because the
// creature was untapped, the outlet scried or surveiled, or the trigger
// was another one:
//
//   - Viscera Seer passed with a summoning-sick Elvish Mystic after
//     combat and no creature card in Meren's graveyard
//     (judged-eef5bd52-1491-s2);
//   - Umbral Collar Zealot passed with a summoning-sick Reassembling
//     Skeleton, though Mirko, Obsessive Theorist's end step returns a
//     creature card of less power than Mirko's, and the surveil itself
//     grows Mirko past the Skeleton (judged-f083c10b-1035-s2);
//   - the Zealot passed with a Meteor Golem Meren returns to hand
//     (judged-66e3d3e4-1514-s3).
//
// With the switch and PriceFreeActivations on, an outlet row whose whole
// cost is one creature is priced by what the turn's end leaves:
//
//	  what the outlet does     a scry or a surveil as a rider is priced
//	                           (riders.go), a +1/+1 counter on its source
//	                           as board value, any other effect not at all
//	                           (the row keeps its ordinary price)
//	+ what the death pays      DeathPayoff per payoff row, Meren's own
//	                           experience counter among them
//	+ the creature returned    without the counters it had; to hand, what
//	                           a cast of it is worth less that cast's mana
//	- the creature now         untapped and rested: it returns untapped
//
// The creature must have nothing left to do this turn (idleUntilEnd), and
// the trigger must have no other creature card it could take instead, so
// a second sacrifice the same turn keeps its whole price. A creature that
// attacks this turn may die and be such a card, so with one the sacrifice
// waits until combat is over.

// returnRow is an end-step trigger of the bot's that brings a creature
// card back, read off its label: the wire carries no other text for it.
type returnRow struct {
	// lesserPower: only a card with less power than the source's
	// (Mirko). Otherwise any creature card, by mana value (Meren).
	lesserPower bool
	// experience: the source gives an experience counter for each
	// creature of the bot's that dies (Meren).
	experience bool
	// growsOnSurveil: the source gets a +1/+1 counter for each surveil
	// (Mirko). The label says the counter; only the card says when.
	growsOnSurveil bool
}

func endStepReturn(b *protocol.CardView) (returnRow, bool) {
	var r returnRow
	found := false
	for i := range b.AbilityRows {
		if b.AbilityRows[i].Kind != "triggered" {
			continue
		}
		l := strings.ToLower(b.AbilityRows[i].Label)
		switch {
		case strings.Contains(l, "creature card to the battlefield if its mana value is at most your experience counters"):
			r.experience, found = true, true
		case strings.Contains(l, "return target creature card with power less than mirko's from your graveyard to the battlefield"):
			r.lesserPower, found = true, true
		case strings.Contains(l, "put a +1/+1 counter on mirko"):
			r.growsOnSurveil = true
		}
	}
	return r, found
}

// outletEffect is what a free outlet's row buys that recurredSacrifice
// prices: the +1/+1 counter it puts on its source, or its scry or
// surveil. ok is false for any other effect, or a cost beyond the one
// sacrifice.
func outletEffect(row *protocol.ActivatedAbilityView) (counter bool, look int, surveils, ok bool) {
	cost, effect, found := strings.Cut(strings.ToLower(row.Label), ": ")
	if !found || !strings.HasPrefix(cost, "sacrifice ") || strings.Contains(cost, ",") {
		return false, 0, false, false
	}
	effect = strings.TrimSuffix(strings.TrimSpace(effect), ".")
	switch effect {
	case "put a +1/+1 counter on this creature":
		return true, 0, false, true
	case "scry 1":
		return false, 1, false, true
	case "scry 2":
		return false, 2, false, true
	case "surveil 1":
		return false, 1, true, true
	case "surveil 2":
		return false, 2, true, true
	}
	return false, 0, false, false
}

// idleUntilEnd reports whether creature c has nothing left to do before
// the end step: it is tapped and out of combat, or it can neither attack
// in what is left of the turn nor tap for an ability of its own.
func (st *state) idleUntilEnd(c *protocol.CardView) bool {
	if c.AttackingTarget != "" || c.BlockingTarget != "" || len(c.BlockingTargets) > 0 {
		return false
	}
	combat := stepUpcoming(st.view, "declare_attackers")
	if combat {
		for i := range c.AbilityRows {
			if c.AbilityRows[i].Kind == "static" {
				// A lord is worth keeping for the attack.
				return false
			}
		}
	}
	if c.Tapped {
		return true
	}
	if combat && couldAttack(c) {
		return false
	}
	if c.SummoningSick {
		return true
	}
	for i := range c.ManaAbilities {
		if c.ManaAbilities[i].TapCost {
			return false
		}
	}
	for i := range c.ActivatedAbilities {
		if c.ActivatedAbilities[i].TapCost {
			return false
		}
	}
	return true
}

// recurredOutletValue prices one activation of a free sacrifice outlet
// whose creature the bot's end step returns (see the file comment). ok is
// false for any other activation, or with the switch off.
func (p *Policy) recurredOutletValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, cp activateParams) (float64, bool) {
	if !p.cfg.PriceFreeActivations || !p.cfg.SacrificesRecur || src == nil || row == nil || src.Controller != st.me || st.seat == nil || !st.myTurn ||
		len(cp.SacrificeIDs) != 1 || cp.SacrificeIDs[0] == src.InstanceID || len(cp.Targets) > 0 ||
		row.TapCost || row.ManaCost != "" || row.LifeCost > 0 || row.SacrificeSelf || !stepUpcoming(st.view, "end") {
		return 0, false
	}
	counter, look, surveils, ok := outletEffect(row)
	if !ok || (counter && src.CantHaveCounters) {
		return 0, false
	}
	c := st.bf[cp.SacrificeIDs[0]]
	if c == nil || c.Controller != st.me || c.Owner != st.me || !isCreature(c) || c.IsToken || c.IsCommander ||
		len(c.ExiledIfItDies) > 0 || !st.idleUntilEnd(c) {
		return 0, false
	}
	body := *c
	body.Tapped, body.SummoningSick, body.Counters = false, false, nil
	for kind, n := range c.Counters {
		switch kind {
		case "+1/+1":
			n = -n
		case "-1/-1":
		default:
			return 0, false
		}
		body.Power += n
		body.Toughness += n
	}
	for _, b := range st.bfCards() {
		if h := st.attach.hostOf(b); h != nil && h.InstanceID == c.InstanceID {
			return 0, false
		}
	}
	perCounter := float64(st.counterMultiplier()) * (st.w.Power + st.w.Toughness)
	fights := stepUpcoming(st.view, "declare_attackers") || stepUpcoming(st.view, "combat_damage")
	best, back := 0.0, false
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.InstanceID == c.InstanceID || b.Unimplemented {
			continue
		}
		r, found := endStepReturn(b)
		if !found {
			continue
		}
		power, v := b.Power, 0.0
		if r.growsOnSurveil && surveils && !b.CantHaveCounters {
			power += st.counterMultiplier()
			v += perCounter
		}
		takes := func(g *protocol.CardView, gPower int) bool {
			return isCreature(g) && (!r.lesserPower || gPower < power)
		}
		if !takes(c, body.Power) {
			continue
		}
		taken := false
		for i := range st.seat.Graveyard.Cards {
			g := &st.seat.Graveyard.Cards[i]
			taken = taken || takes(g, g.Power)
		}
		for _, o := range st.bfCards() {
			// Nor one that may die in the combat still to come. The
			// trigger's own source is not one: it can't return itself.
			taken = taken || (fights && o.Controller == st.me && o.Owner == st.me && !o.IsToken && !o.IsCommander &&
				o.InstanceID != c.InstanceID && o.InstanceID != b.InstanceID && (o.AttackingTarget != "" || couldAttack(o)) && takes(o, o.Power))
		}
		if taken {
			continue
		}
		mv := manaValue(c.ManaCost, 0)
		if r.experience {
			v += p.cfg.DeathPayoff
		}
		if r.experience && mv > st.seat.Counters["experience"]+1 {
			v += p.returnedToHandValue(st, &body) - p.cfg.SpellPerMana*float64(mv)
		} else {
			v += st.permanentValue(&body) + p.entersValue(st, &body, cardPurpose(c)) + p.enterRemovalValue(st, entersRemoves(c))
		}
		if !back || v > best {
			best, back = v, true
		}
	}
	if !back {
		return 0, false
	}
	whole := *c
	whole.Tapped, whole.SummoningSick = false, false
	v := best - (1-p.dyingAnyway(st, c))*st.permanentValue(&whole)
	v += p.cfg.DeathPayoff * float64(st.deathPayoffRows(cp.SacrificeIDs))
	if counter {
		v += perCounter
	}
	return v + p.riderValue(st, riderSet{scry: look}, nil), true
}
