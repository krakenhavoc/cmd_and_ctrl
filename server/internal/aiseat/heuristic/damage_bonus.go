package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_bonus.go is Config.DamageAmplifiers (#6638): a permanent that
// makes its controller's damage to opponents bigger.
//
// In judged-57d52b68-1157-s2 (#3615 round 5) the mono-red seat had
// Purphoros, two Goblins and five mana, and held Torbran, Thane of Red
// Fell beside Fable of the Mirror-Breaker. Torbran first makes Fable's
// Goblin a Purphoros trigger of 4 to each opponent instead of 2, and
// every Goblin swing 2 bigger. The bot cast Hellrider: Torbran's text is
// a replacement on damage, and nothing on the wire said what it adds,
// so it was priced as its 2/4 body.
//
// The catalog now declares the bonus (Purpose.DamageBonus: Torbran +2
// for a red source, Fiery Emancipation and City on Fire ×3, Twinflame
// Tyrant, Angrath's Marauders and Gisela ×2), and the bot reads it in
// three places:
//
//   - Combat (lethalCombat): an attacker's damage is its power with its
//     controller's amplifiers applied, so a swing that only kills under
//     Torbran is seen as a kill, in the attack and in the kill search.
//   - The kill search (lethal_search.go): an amplifier in the bot's hand
//     is a piece, cast first in its line, and every damage event after
//     it (burn, a cast or enter trigger's damage, the attack) is
//     counted with its bonus. Life loss is not damage and gets none.
//   - The cast price (amplifierYield): the extra damage the bonus adds
//     to the bot's damage sources over engine_yield.go's window, at
//     DamageToOpponent a point: its attackers, its creature-enter,
//     upkeep and cast payoffs' damage, and the burn in its hand.
//
// Several amplifiers apply in the order the affected player chooses
// (CR 616.1), so each event is counted at the smaller order: every
// multiplier, then every addition.

// ampsOf is the damage amplifiers ctrl controls on the battlefield, nil
// with the config off.
func (st *state) ampsOf(ctrl string) []*protocol.DamageBonusView {
	if !st.damageAmps || st.view == nil {
		return nil
	}
	var out []*protocol.DamageBonusView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == ctrl && c.Purpose != nil && c.Purpose.DamageBonus != nil && !c.Unimplemented &&
			st.lifeAmpLive(c.Purpose.DamageBonus, ctrl) {
			out = append(out, c.Purpose.DamageBonus)
		}
	}
	return out
}

// ampsByController is ampsOf for every controller at once, from one
// pass over the battlefield: ampsByController()[c] holds what ampsOf(c)
// returns, in the same order. incomingAmps reads every seat's, and asked
// ampsOf once per pair of seats, a full battlefield scan each: 36 at an
// Emperor table, for every opposing commander's hit a crack-back sort
// compares (data160).
func (st *state) ampsByController() map[string][]*protocol.DamageBonusView {
	if !st.damageAmps || st.view == nil {
		return nil
	}
	var out map[string][]*protocol.DamageBonusView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Purpose != nil && c.Purpose.DamageBonus != nil && !c.Unimplemented &&
			st.lifeAmpLive(c.Purpose.DamageBonus, c.Controller) {
			if out == nil {
				out = map[string][]*protocol.DamageBonusView{}
			}
			out[c.Controller] = append(out[c.Controller], c.Purpose.DamageBonus)
		}
	}
	return out
}

// ampMatches reports whether amplifier a applies to a source of colours
// cols. One that names its sources by their +1/+1 counters
// (PlusOneCounterSources, #7729) never does here: only ampDamageOf sees
// the source.
func ampMatches(a *protocol.DamageBonusView, cols []string) bool {
	if a.PlusOneCounterSources {
		return false
	}
	if a.Colors == "" {
		return true
	}
	for _, c := range cols {
		if c != "" && strings.Contains(a.Colors, c) {
			return true
		}
	}
	return false
}

// ampDamage is d damage from a source of colours cols to an opponent,
// with amps applied: every multiplier, then every addition. Zero or
// less stays as it is.
func ampDamage(d int, cols []string, amps []*protocol.DamageBonusView) int {
	if d <= 0 || len(amps) == 0 {
		return d
	}
	mult, plus := 1, 0
	for _, a := range amps {
		if !ampMatches(a, cols) {
			continue
		}
		if a.Times >= 2 && mult < 64 {
			mult *= a.Times
		}
		plus += a.Plus
	}
	return d*mult + plus
}

// ampDamageOf is d damage from source c with amps applied, counting
// under Config.CounterDamageDoublers the ones whose sources are
// creatures with a +1/+1 counter when c is one (#7729: Uncivil Unrest).
func (st *state) ampDamageOf(c *protocol.CardView, d int, amps []*protocol.DamageBonusView) int {
	if c == nil {
		return ampDamage(d, nil, amps)
	}
	if st == nil || !st.counterAmps || !isCreature(c) || c.Counters["+1/+1"] <= 0 {
		return ampDamage(d, c.Colors, amps)
	}
	var out []*protocol.DamageBonusView
	for _, a := range amps {
		if a.PlusOneCounterSources {
			b := *a
			b.PlusOneCounterSources = false
			a = &b
		}
		out = append(out, a)
	}
	return ampDamage(d, c.Colors, out)
}

// ampExtra is what amps add to d damage from a source of colours cols.
func ampExtra(d int, cols []string, amps []*protocol.DamageBonusView) int {
	return ampDamage(d, cols, amps) - d
}

// ampAttackers is attackers with their controllers' amplifiers applied
// to their power, and extra (the kill search's line) on the bot's own:
// copies, so the view is untouched. The slice is returned as it is when
// nothing applies.
func ampAttackers(st *state, attackers []*protocol.CardView, extra []*protocol.DamageBonusView) []*protocol.CardView {
	if st == nil || !st.damageAmps || len(attackers) == 0 {
		return attackers
	}
	byCtrl := map[string][]*protocol.DamageBonusView{}
	var out []*protocol.CardView
	for i, a := range attackers {
		amps, ok := byCtrl[a.Controller]
		if !ok {
			amps = st.ampsOf(a.Controller)
			if a.Controller == st.me && len(extra) > 0 {
				amps = append(slices.Clip(amps), extra...)
			}
			// #7841: a bonus to the life an opponent loses doesn't make
			// the attacker hit its blockers harder; lethalCombatWith
			// counts it on what connects (lifeLossTimes).
			amps = damageOnlyAmps(amps)
			byCtrl[a.Controller] = amps
		}
		p := st.ampDamageOf(a, a.Power, amps)
		if p == a.Power {
			continue
		}
		if out == nil {
			out = slices.Clone(attackers)
		}
		c := *a
		c.Power = p
		out[i] = &c
	}
	if out == nil {
		return attackers
	}
	return out
}

// amplifierYield is what casting amplifier c adds through the damage it
// makes bigger: the extra damage to opponents over the window, at
// DamageToOpponent a point. Zero for a card that declares none, and with
// the config off.
func (p *Policy) amplifierYield(st *state, c *protocol.CardView) float64 {
	if !p.cfg.DamageAmplifiers || st.view == nil || st.seat == nil || c == nil || c.Unimplemented ||
		c.Purpose == nil || c.Purpose.DamageBonus == nil || len(st.opps) == 0 {
		return 0
	}
	if c.Purpose.DamageBonus.OpponentsLifeOnOwnTurn && !p.cfg.OwnTurnLifeDoublers {
		return 0
	}
	amp := []*protocol.DamageBonusView{c.Purpose.DamageBonus}
	opps := float64(len(st.opps))
	extra := 0.0
	// Attackers: each of the bot's creatures, and the amplifier itself
	// when it is one, connecting on engineCombatShare of its turns.
	attack := func(b *protocol.CardView) {
		if isCreature(b) && !hasKeyword(b, "defender") && combatPower(b) > 0 {
			extra += float64(ampExtra(combatPower(b), b.Colors, amp)) * engineTurns * engineCombatShare
		}
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me {
			attack(b)
		}
	}
	if isCreature(c) {
		attack(c)
	}
	// The bot's damage payoffs: each one's damage to each opponent, as
	// often as engine_yield.go expects it to fire.
	casts := float64(len(st.expectedCreatureCasts(c)))
	spells := 0.0
	for i := range st.seat.Hand.Cards {
		if h := &st.seat.Hand.Cards[i]; h.InstanceID != c.InstanceID && !isLand(h) {
			spells++
		}
	}
	spells = min(spells, engineTurns)
	rows := func(src *protocol.CardView) {
		for i := range src.AbilityRows {
			r := &src.AbilityRows[i]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil {
				continue
			}
			switch {
			case untypedEnterPayoff(pp) != nil:
				extra += float64(ampExtra(pp.CreatureEnterPayoff.DamageEachOpponent, src.Colors, amp)) * opps * casts
			case pp.CastPayoff != nil:
				extra += float64(ampExtra(pp.CastPayoff.DamageEachOpponent, src.Colors, amp)) * opps * spells
			case pp.Fires == "your_upkeep":
				extra += float64(ampExtra(pp.DamageEachOpponent, src.Colors, amp)) * opps * engineTurns
			}
		}
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me {
			rows(b)
		}
	}
	// The burn in hand, once each: a spell's damage to each opponent, and
	// its biggest damage entry.
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if h.InstanceID == c.InstanceID || h.Purpose == nil || isCreature(h) {
			continue
		}
		extra += float64(ampExtra(h.Purpose.DamageEachOpponent, h.Colors, amp)) * opps
		// Torbran's bonus reaches an opponent's permanent too, so the
		// entry counts whether it is aimed at a face or a creature.
		best := 0
		if h.Purpose.Targets != nil {
			for _, e := range *h.Purpose.Targets {
				best = max(best, ampExtra(e.Damage, h.Colors, amp))
			}
		}
		extra += float64(best)
	}
	return p.cfg.DamageToOpponent * extra
}
