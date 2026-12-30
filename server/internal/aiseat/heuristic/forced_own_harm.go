package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// forced_own_harm.go is #9594 (trig126), under Config.TeamTriggerLosses
// beside forcedOwnExileCost: a
// cast whose mandatory enters trigger must destroy, put -1/-1 counters on,
// or deal lethal damage to a permanent of the bot's side, with no opposing
// one legal, is charged the cheapest of those losses.
//
// A trigger's target is chosen as it goes on the stack (CR 603.3d), and a
// target the rules demand is chosen even when every legal one is the
// bot's own. The pick was already priced right: with only the bot's
// creatures legal, Nekrataal, Bone Shredder and Skinrender kill the
// cheapest. The cast was not: fuel.go priced it as the bare body. In
// trig126's real-engine probe (the opponents with only lands, the bot with
// Atraxa and a 1/1 Elf) Nekrataal was cast at +2.45 to destroy the Elf,
// and Skinrender at +3.25 to put three -1/-1 counters on the Elf, itself
// or Atraxa. #8643 charges a forced exile (forcedOwnExileCost) and #9585 a
// forced bounce (forcedOwnBounceCost); all three read the board through
// forcedOwnPickCost.
//
// What each costs is what the pick then takes: a destroy the permanent
// (less what its death pays, as shrink_credit.go reads a kill); -1/-1
// counters what they take off a creature, or the whole of one they kill
// (shrinkLoss); damage nothing unless it is lethal. So Flametongue Kavu
// into the bot's own 7/7 is charged nothing: the 4 damage wears off.
//
// The -1/-1 counters and the damage are read from the row's declared
// target entry (ADR 0126): a lasting harm whose Pump is -n/-n
// (effects.LastingShrink, Skinrender's 3) and a Damage amount
// (effects.DamageToTarget, Flametongue Kavu's 4). A destroy is read from
// the label's "destroy target", as forcedOwnExileCost reads its exile.
//
// Off (the baseline and `heuristic-without:TeamTriggerLosses`) the cast
// is priced as the bare body, as before.

// forcedOwnPickCost is the cheapest loss among the permanents of the bot's
// side that a mandatory enters trigger of c, with lowercase text l, must
// take: 0 when the trigger may take nothing ("up to"), aims only at an
// opponent's permanents, has an opposing permanent to take, or has none.
// self counts c itself, unless the text says "another"; takes says which
// permanents the text can target, and loss what losing one costs.
func (p *Policy) forcedOwnPickCost(st *state, c *protocol.CardView, l string, self bool,
	takes func(*protocol.CardView) bool, loss func(*protocol.CardView) float64) float64 {
	if strings.Contains(l, "up to") || strings.Contains(l, "opponent") || strings.Contains(l, "don't control") {
		return 0
	}
	least, found := 0.0, false
	if self && !strings.Contains(l, "another") && takes(c) {
		least, found = loss(c), true
	}
	for j := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[j]
		if b.InstanceID == c.InstanceID || !takes(b) {
			continue
		}
		if p.opposingCard(st, b) {
			return 0
		}
		if v := loss(b); !found || v < least {
			least, found = v, true
		}
	}
	if found && least > 0 {
		return least
	}
	return 0
}

// harmTargetEntry is the declared target entry of a triggered row's first
// target clause: its -1/-1 counters (a lasting harm whose Pump lowers
// power and toughness alike) and its printed damage.
func harmTargetEntry(r *protocol.AbilityRowView) (counters, damage int) {
	if r.Purpose == nil || r.Purpose.Targets == nil {
		return 0, 0
	}
	for _, t := range *r.Purpose.Targets {
		if t.Slot != 0 {
			continue
		}
		if t.Lasting == "harm" && t.Pump != nil && t.Pump.Toughness < 0 && t.Pump.Power == t.Pump.Toughness {
			counters = -t.Pump.Toughness
		}
		damage = t.Damage
	}
	return counters, damage
}

// forcedOwnHarmCost is what casting c costs when its enters trigger must
// destroy, shrink or burn one of the bot's side's permanents.
func (p *Policy) forcedOwnHarmCost(st *state, c *protocol.CardView) float64 {
	if !p.cfg.TeamTriggerLosses || c == nil || st.view == nil {
		return 0
	}
	var cost float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || !r.Enters {
			continue
		}
		l := strings.ToLower(r.Label)
		// Text aimed at the bot's own on purpose ("target creature you
		// control") is the card's design, priced elsewhere; a return or
		// an exile is forcedOwnBounceCost's or forcedOwnExileCost's.
		// "may" is a trigger the bot can decline. An optional trigger whose
		// text doesn't say so (Noxious Gearhulk's) is charged: the wire
		// does not mark it.
		if strings.Contains(l, "you control") || strings.Contains(l, "return") || strings.Contains(l, "exile") || strings.Contains(l, "may") {
			continue
		}
		takes := func(b *protocol.CardView) bool { return harmLabelTakes(st, l, b) }
		counters, damage := harmTargetEntry(r)
		switch {
		case strings.Contains(l, "destroy target"):
			cost += p.forcedOwnPickCost(st, c, l, true, takes, func(b *protocol.CardView) float64 {
				return p.shrinkKillLoss(st, b, st.permanentValue(b)+p.engineYieldValue(st, b))
			})
		case counters > 0:
			n := counters
			cost += p.forcedOwnPickCost(st, c, l, true, takes, func(b *protocol.CardView) float64 {
				return p.shrinkLoss(st, b, n)
			})
		case damage > 0:
			n := damage
			cost += p.forcedOwnPickCost(st, c, l, true, takes, func(b *protocol.CardView) float64 {
				if !isCreature(b) || !damageKills(c, b, limitedDamage(b, n)) {
					return 0
				}
				return p.shrinkKillLoss(st, b, st.permanentValue(b)+p.engineYieldValue(st, b))
			})
		}
	}
	return cost
}

// harmColors names the colours a "non<colour>" restriction rules out.
var harmColors = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

// harmLabelTakes reports whether the lowercase trigger text l can target
// permanent b: of a card type it names (exileLabelTakes), of none of the
// types or colours a "non-" word rules out, and targetable by the bot (an
// opponent's hexproof, anyone's shroud).
func harmLabelTakes(st *state, l string, b *protocol.CardView) bool {
	if hasKeyword(b, "shroud") || (b.Controller != st.me && hasKeyword(b, "hexproof")) {
		return false
	}
	var kept []string
	for _, w := range strings.FieldsFunc(l, func(r rune) bool { return r == ' ' || r == ',' || r == '.' }) {
		x, ok := strings.CutPrefix(w, "non")
		if !ok {
			kept = append(kept, w)
			continue
		}
		x = strings.TrimPrefix(x, "-")
		if col, ok := harmColors[x]; ok && (hasColor(b, col) || strings.Contains(b.ManaCost, "{"+col+"}")) {
			return false
		}
		if (x == "token" && b.IsToken) || isType(b, x) {
			return false
		}
	}
	return exileLabelTakes(strings.Join(kept, " "), b)
}
