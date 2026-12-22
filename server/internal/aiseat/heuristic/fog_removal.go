package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fog_removal.go is #7172's Config.FogBeforeRemoval: a creature whose own
// sacrifice is a Fog is sacrificed in response to removal on an
// opponent's turn when the attack that opponent can make this turn kills
// the bot.
//
// Spore Frog's row ("Sacrifice this creature: Prevent all combat damage
// that would be dealt this turn") declares only `prevent`, so with
// anything on the stack it was priced as a defensive answer with nothing
// it answers there, and nothing weighed an attack not yet declared. In
// 153500 round 14 group-hug, on 26 life, let Ephara's Dispersal bounce
// the Frog in the active seat's precombat main and then died to 26 flying
// power. Sacrificed in response, the Frog prevents all combat damage that
// turn.
//
// The same row was held in the declare blockers step too, with nothing on
// the stack, while the combat damage coming at the bot killed it: a
// defensive answer with nothing to answer waits (answers.go), and
// combatDamageSave prices only a spell.
//
// With the switch on, an untargeted row that sacrifices its own source and
// declares `prevent` (and no other answer or payoff) is credited with
// shieldLethalSave on an opponent's turn, before its combat damage is
// done, with no Fog of the bot's already on the stack, when either:
//
//   - blocks are known (the declare blockers step, or first strike
//     damage) and the combat damage still coming at the bot kills it
//     (incomingCombatDamage), by life or one commander's damage; or
//   - an opponent's spell or ability on the stack targets the source, or
//     a declared sweep there takes it, so the Fog is lost if held, and
//     the active seat's attack kills the bot: once attackers are
//     declared, the creatures attacking the bot; before, every creature
//     of the active seat's that could attack this turn (couldAttack).
//     Either is matched against the bot's untapped creatures other than
//     the source as the crack-back matches them (crackUnblocked).

// fogRow reports whether row, on src, is a self-sacrifice that prevents
// combat damage and does nothing else.
func fogRow(row *protocol.ActivatedAbilityView) bool {
	return row != nil && row.SacrificeSelf && defensiveAnswerOnly(row.Purpose) && row.Purpose.Declares("prevent") &&
		!row.Purpose.Declares("survive") && !row.Purpose.Declares("protect")
}

// fogBeforeRemoval reports whether activating fog row `row` on src now
// is the bot's only chance to stop a lethal attack this turn.
func (p *Policy) fogBeforeRemoval(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if !p.cfg.FogBeforeRemoval || st.myTurn || st.myEval == nil || src == nil || src.Controller != st.me || !fogRow(row) {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat", "declare_attackers", "declare_blockers", "first_strike_damage":
	default:
		return false
	}
	if p.shieldOnStack(st) || st.fogOnStack() {
		return false
	}
	if st.step == "declare_blockers" || st.step == "first_strike_damage" {
		return st.blockedCombatKills()
	}
	if !st.targetedByAnOpponent(src.InstanceID) && st.stackSweepShare(src) <= 0 {
		return false
	}
	return st.activeAttackKills(src)
}

// fogOnStack reports whether a Fog row of the bot's (fogRow) is already
// on the stack: an ability of its own whose source is in its graveyard,
// sacrificed for it.
func (st *state) fogOnStack() bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind == "spell" {
			continue
		}
		src := st.graveyard[it.SourceCardID]
		if src == nil {
			continue
		}
		for j := range src.ActivatedAbilities {
			if fogRow(&src.ActivatedAbilities[j]) {
				return true
			}
		}
	}
	return false
}

// blockedCombatKills reports whether the combat damage coming at the bot
// through its blocks kills it, by life or one commander's damage.
func (st *state) blockedCombatKills() bool {
	dmg, cmdr := st.incomingCombatDamage(nil)
	return cmdr || (!st.myEval.CantLoseLife && dmg > 0 && dmg >= st.myEval.Life)
}

// activeAttackKills reports whether the active seat's combat this turn
// kills the bot, with src not among its blockers.
func (st *state) activeAttackKills(src *protocol.CardView) bool {
	declared := false
	for i := range st.view.Battlefield.Cards {
		if st.view.Battlefield.Cards[i].AttackingTarget != "" {
			declared = true
			break
		}
	}
	if declared || st.step == "declare_attackers" {
		var at []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			if a := &st.view.Battlefield.Cards[i]; a.AttackingTarget == st.me {
				at = append(at, a)
			}
		}
		return st.attackKills(at, src)
	}
	as := st.view.Turn.ActiveSeat
	if as < 0 || as >= len(st.view.Seats) {
		return false
	}
	active := st.view.Seats[as].ID
	var at []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == active && couldAttack(a) && !hasRestriction(a, "cant_attack") {
			at = append(at, a)
		}
	}
	return st.attackKills(at, src)
}

// attackKills reports whether attackers kill the bot against its
// untapped creatures other than src, by life or one commander's damage.
func (st *state) attackKills(attackers []*protocol.CardView, src *protocol.CardView) bool {
	if len(attackers) == 0 {
		return false
	}
	var home []*protocol.CardView
	for _, c := range homeBlockers(st) {
		if c.InstanceID != src.InstanceID {
			home = append(home, c)
		}
	}
	life := st.myEval.Life
	weight := func(a *protocol.CardView) float64 {
		if st.cmdrKills(a) {
			return float64(max(life, combatPower(a), 1))
		}
		return float64(combatPower(a))
	}
	dmg := 0
	for _, a := range crackUnblocked(st, attackers, home, weight) {
		if st.cmdrKills(a) {
			return true
		}
		if !hasKeyword(a, "infect") {
			dmg += combatPower(a)
		}
	}
	return !st.myEval.CantLoseLife && dmg >= life
}
