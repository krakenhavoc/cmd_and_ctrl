package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_host_triggers.go is Config.PriceHostTriggers (#7669): the triggers
// an Equipment's host fires by attacking or by dealing combat damage, as
// part of what attach_host.go ranks the hosts by.
//
// attach_host.go reads static rows only, so Sword of the Animist's "whenever
// equipped creature attacks" was worth the same on a creature cast this turn
// as on one that can attack, and Mage Slayer, which has no static row, kept
// the flat price on every host.
//
// The wire says which event a row waits for (AbilityRowView.HostTrigger).
// One firing is worth what the row's purpose declares, priced as any other
// firing is (firingValue), or hostTriggerFlat when it declares no amount,
// which today is every such row. A host is credited with that much for an
// attack it can make this turn and hostTriggerLater of it for later turns,
// each times how likely the event is with the grant on it
// (hostTriggerChance). A first equip only: a move off one of the bot's own
// creatures keeps equip_move.go's rule.

// hostTriggerFlat is what one firing of a row that declares no amount is
// worth: half a card (Weights.Hand is 1.20), and less than a point of power,
// so an unread trigger breaks close calls and does not outweigh the grant.
const hostTriggerFlat = 0.60

// hostTriggerLater is the share of a firing credited for the turns after
// this one, whatever the host can do now.
const hostTriggerLater = 0.5

// hostTriggerLosing is the chance credited to an attack trigger whose host
// attacks only at a loss: the bot will seldom send it.
const hostTriggerLosing = 0.25

// hostTriggerChump is the chance credited to a damage trigger whose host
// could be blocked, though no block profits the defender: it may chump.
const hostTriggerChump = 0.5

// hostTrigger is one triggered row of an Equipment that its host's combat
// fires, and what one firing is worth.
type hostTrigger struct {
	hit   bool // combat damage; an attack otherwise
	value float64
}

// hostGrant is what src gives a host: its static grant (readAttachGrant)
// and, with Config.PriceHostTriggers, the triggers its host fires. False
// when neither reads, and when src lowers toughness: a host that may die of
// it is not one to rank by the trigger.
func (p *Policy) hostGrant(st *state, src *protocol.CardView) (attachGrant, bool) {
	g, ok := readAttachGrant(src)
	if !p.cfg.PriceHostTriggers {
		return g, ok
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if m := attachPumpRe.FindStringSubmatch(strings.TrimSpace(r.Label)); !ok && r.Kind == "static" && m != nil && strings.HasPrefix(m[2], "-") {
			return attachGrant{}, false
		}
		if r.Kind != "triggered" || (r.HostTrigger != "attacks" && r.HostTrigger != "combat_damage") {
			continue
		}
		t := hostTrigger{hit: r.HostTrigger == "combat_damage", value: hostTriggerFlat}
		if r.Purpose != nil {
			if v := st.firingValue(p.cfg, r.Purpose); v != 0 {
				t.value = v
			}
			// #8338: Delver's Torch ventures (venture_conditions.go).
			if p.cfg.PriceVentureConditions && r.Purpose.Fires == "host_attacks" && r.Purpose.Ventures > 0 {
				t.value = p.ventureValue(st, r.Purpose.Ventures)
			}
		}
		g.triggers = append(g.triggers, t)
	}
	return g, ok || len(g.triggers) > 0
}

// hostTriggerGain is what g's triggers add on host.
func (p *Policy) hostTriggerGain(st *state, g attachGrant, host *protocol.CardView) float64 {
	if len(g.triggers) == 0 {
		return 0
	}
	up := g.newOn(host).with(host)
	// with names a protection as printed; the block check compares the
	// wire's colour.
	up.Protection = slices.Clone(up.Protection)
	for i := range up.Protection {
		for wire, word := range colorWords {
			if q := &up.Protection[i]; q.Kind == "quality" && strings.EqualFold(q.Value, word) {
				q.Kind, q.Value = "color", wire
			}
		}
	}
	if hasKeyword(up, "haste") {
		up.SummoningSick = false
	}
	v := 0.0
	for _, t := range g.triggers {
		turns := hostTriggerLater
		if st.leavesThisTurn(p.cfg, host) != "" {
			turns = 0 // #7865: no later turn on a creature that leaves
		}
		if st.firesThisTurn(t, up) {
			turns++
		}
		v += t.value * turns * p.hostTriggerChance(st, t, up)
	}
	return v
}

// firesThisTurn reports whether c, one of the bot's creatures, still has
// the combat that fires t ahead of it this turn.
func (st *state) firesThisTurn(t hostTrigger, c *protocol.CardView) bool {
	if !st.myTurn {
		return false
	}
	if c.AttackingTarget != "" {
		// Its attack is declared: only the damage is still to come.
		return t.hit && st.attackersDeclared()
	}
	return couldAttack(c) && (st.step == "precombat_main" || st.step == "begin_combat" || st.beforeAttackers())
}

// hostTriggerChance is how likely c's combat is to fire t against the
// opponent it does best against: for a hit, whether it gets past that
// opponent's untapped creatures; for an attack, whether the attack is one
// the bot would make. Zero for a creature that can't attack.
func (p *Policy) hostTriggerChance(st *state, t hostTrigger, c *protocol.CardView) float64 {
	if combatPower(c) <= 0 || hasKeyword(c, "defender") || hasRestriction(c, "cant_attack") {
		return 0
	}
	best := 0.0
	for _, o := range st.opps {
		if o == nil || o.Eliminated || (t.hit && o.NoDamage) || (c.AttackingTarget != "" && c.AttackingTarget != o.ID) {
			continue
		}
		if !p.grantReaches(st, c, o.ID) {
			continue
		}
		chance := 0.0
		if blocks := blockersOn(st, c.InstanceID); c.AttackingTarget != "" && len(blocks) > 0 {
			// Blocks are declared: it stays blocked (CR 509.1h).
			if connects(c, blocks) > 0 {
				chance = 1
			}
			best = max(best, chance)
			continue
		}
		v, reason := p.attackValueOf(st, c, o, defenderBlockers(st, o.ID), 0, 0)
		switch {
		case connectsReason(reason), !t.hit && v > 0:
			chance = 1
		case !t.hit:
			chance = hostTriggerLosing
		case reason == "blockers can't profit":
			chance = hostTriggerChump
		}
		best = max(best, chance)
	}
	return best
}
