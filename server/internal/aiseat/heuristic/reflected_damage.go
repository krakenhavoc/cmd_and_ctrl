package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// reflected_damage.go is Config.ReflectedDamageKills (#6610): the damage
// the bot's blocked creatures are dealt, and deal on to the player.
//
// judged-1b6d3b51-2405-s2: a seat on 11 with eight untapped blockers of 41
// toughness, against 34 trampling power, most of it Dinosaurs, with
// Wrathful Raptors ("whenever a Dinosaur you control is dealt damage, it
// deals that much damage to any target that isn't a Dinosaur"). The
// block model let the blockers' toughness hold the whole swing. But a
// blocker takes min(power, toughness) off a trampling Dinosaur and hands
// its own power back, so a 7/7 in front of one saves the seat nothing.
//
// The row declares ReflectsDamageOf. reflectedBound is a lower bound on
// what such a team deals the defender, whatever the blocks:
//
//	Σ power of the reflecting attackers − Σ over blockers of the most
//	that blocker can save in front of any one of them
//
// where a blocker saves what it absorbs (its toughness against a
// trampler, all of the power against anything else) less its own power.
// Several blockers on one attacker save no more than their sum. The
// other attackers are left out, so what they add only makes it low. It
// is 0 whenever the count could be wrong: a blocker with first strike or
// double strike could kill the source or a Dinosaur before the regular
// damage, and a seat the trigger can't target or damage takes none. An
// attacker that strikes first may kill its blocker before that blocker
// deals damage, so nothing is handed back for it.
//
// The block model's other two bounds stand beside it; the larger counts
// (lethalCombatWith, unblockedPower). A lifelink blocker's gain comes off
// after it, as before (lifelink_blocks.go).

// reflectedSubtypes is the subtypes whose damage the bot's permanents
// deal on.
func (st *state) reflectedSubtypes() []string {
	var out []string
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented || st.doomedOnStack(c, true, true) {
			continue
		}
		if s := reflectsDamageOf(c); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// reflectsDamageOf is the subtype a triggered row of c declares.
func reflectsDamageOf(c *protocol.CardView) string {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.ReflectsDamageOf != "" {
			return r.Purpose.ReflectsDamageOf
		}
	}
	return ""
}

// reflectsAny reports whether creature c is of one of subs.
func reflectsAny(c *protocol.CardView, subs []string) bool {
	return slices.ContainsFunc(subs, func(s string) bool { return typeLineWord(c.TypeLine, s) })
}

// untargetable reports whether seat can't be the target of the bot's
// triggers. A narrower hexproof or protection counts too.
func (st *state) untargetable(seat string) bool {
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == seat {
			return slices.ContainsFunc(s.Keywords, func(k string) bool {
				return k == "shroud" || strings.HasPrefix(k, "hexproof") || strings.HasPrefix(k, "protection from ")
			})
		}
	}
	return false
}

// reflectedBound is the least the reflecting attackers of the bot's
// swing deal defender, through the blocks and by the damage they are
// dealt. 0 when there are none or the count could be wrong.
func reflectedBound(st *state, defender string, attackers, blockers []*protocol.CardView) int {
	if st == nil || !st.reflectedDamage || st.view == nil || defender == st.me {
		return 0
	}
	subs := st.reflectedSubtypes()
	if len(subs) == 0 {
		return 0
	}
	if e := st.evals[defender]; e == nil || e.NoDamage || st.untargetable(defender) {
		return 0
	}
	var team []*protocol.CardView
	total := 0
	for _, a := range attackers {
		if a.Controller == st.me && combatPower(a) > 0 && !hasKeyword(a, "infect") && reflectsAny(a, subs) {
			team = append(team, a)
			total += combatPower(a)
		}
	}
	for _, b := range blockers {
		if firstStrikes(b) {
			return 0
		}
		most := 0
		for _, a := range team {
			if !couldBlock(st, defender, a, b) || protectedFrom(a, b) {
				continue
			}
			saves := combatPower(a)
			if hasKeyword(a, "trample") {
				saves = min(saves, toughAbsorb(a, b))
			}
			if !firstStrikes(a) {
				saves -= max(combatPower(b), 0)
			}
			most = max(most, saves)
		}
		total -= most
	}
	return max(total, 0)
}

// reflectTargetValue aims the reflected damage of the bot's own attack at
// the seat it can finish: the attacked opponent with the least life left,
// when that is no more than the power its creatures had to deal. It prices
// a prompt that does not say how much its creature was dealt (one that does
// is trigger_damage.go's, #9418), and a blocker that
// died in the same combat is already in the graveyard when the trigger
// takes its target (CR 704.3), so the creature cards there count too: an
// estimate from above, that costs a removal's worth of damage when it is
// wrong. ok is false for any other prompt, whose price is unchanged.
func (p *Policy) reflectTargetValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.ReflectedDamageKills || !st.myTurn || ch == nil || len(targets) != 1 ||
		(st.step != "combat_damage" && st.step != "first_strike_damage") {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil {
		src = st.graveyard[ch.Source]
	}
	if src == nil || (src.Controller != "" && src.Controller != st.me) || reflectsDamageOf(src) == "" {
		return 0, false
	}
	// With no attacker left alive, any opponent will do.
	attacking := st.myAttackers() > 0
	seat, life := "", 0
	for _, o := range st.opps {
		if o.Eliminated || o.Life <= 0 || o.CantLoseLife || o.NoDamage || (attacking && len(committedAttackers(st, o)) == 0) {
			continue
		}
		power := 0
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; c.Controller == o.ID && isCreature(c) {
				power += max(combatPower(c), 0)
			}
		}
		for _, c := range st.graveyard {
			if c.Owner == o.ID && isCreature(c) {
				power += max(combatPower(c), 0)
			}
		}
		if o.Life <= power && (seat == "" || o.Life < life) {
			seat, life = o.ID, o.Life
		}
	}
	if seat == "" {
		return 0, false
	}
	if targets[0].Kind == "player" && targets[0].ID == seat {
		return p.cfg.LethalBonus, true
	}
	return 0, true
}
