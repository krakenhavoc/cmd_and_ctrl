package heuristic

import (
	"cmp"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_puts.go is #7203: a counter at an opponent's spell priced by
// the power the spell puts on the table, when the spell is not itself a
// permanent.
//
// counter_threat.go prices an opponent's spell with no declared sweep
// and no target of the bot's at counterSpellShare × SpellPerMana a mana
// of its mana value. Two kinds of spell sit in that bucket and are worth
// far more. In the instant10 audit (curated table A, develop 26468e061):
//
//   - Overrun (seed 170012, seat 2, turn 9): simic-ramp's six 2/2s and
//     a 3/3 against two blockers. Counterspell priced 1.50 and the bot
//     passed at 23 life; the 5/5 tramplers dealt it 27.
//   - Dread Return on Sheoldred, the Apocalypse (seed 170013, seat 3,
//     turn 5): Mana Drain priced 2.40 and was held; Sheoldred's caster
//     won the game.
//
// Config.CounterTeamPumps prices a spell that declares a team pump
// (Purpose.TeamPump, or a creature spell's enters row that declares one:
// Craterhoof Behemoth), cast by the active player while its attack is
// still to be declared, by what it adds to that player's swing at the
// bot: every creature of the caster's that can attack this turn, pumped
// and not, against the bot's untapped creatures as blockers
// (unblockedPower, the same blocking model the bot's own kill check
// uses). The added damage is priced on the life curve (lifeLossCost)
// and shared among the caster's opponents, as the crack-back shares its
// threat, unless the pumped swing kills the bot and the unpumped one
// does not: then it is the whole loss and Config.CrackBackDeath, since a
// caster with the kill takes it.
//
// Config.CounterReanimations prices a spell with a declared reanimation
// (TargetPurpose.Reanimates) at no less than the body it returns, as
// reanimationValue prices the bot's own: CreatureValue for a creature,
// times leaderBoost for the table's leader, as a permanent spell's body
// is.

// pumpSwingThreat is what the team pump of spell c (stack item it)
// adds to its caster's swing at the bot this turn, in the board's units.
// False when the spell declares no team pump or the window has no attack
// to come from its caster.
func (st *state) pumpSwingThreat(cfg Config, c *protocol.CardView, it *protocol.StackItemView) (float64, bool) {
	if st.view == nil || st.myEval == nil || st.myEval.CantLoseLife || it.Controller == st.me {
		return 0, false
	}
	as := st.view.Turn.ActiveSeat
	if as < 0 || as >= len(st.view.Seats) || !st.isActive(it.Controller) {
		return 0, false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return 0, false
	}
	pp := teamPumpOf(c, it)
	if pp == nil {
		return 0, false
	}
	pump := *pp.TeamPump
	pump.Keywords = slices.Clone(pump.Keywords)
	var self *protocol.CardView
	if isCreature(c) {
		cp := *c
		cp.Tapped = false
		cp.SummoningSick = !hasKeyword(c, "haste")
		cp.AttackingTarget = ""
		self = &cp
	}
	var team []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if b := &st.view.Battlefield.Cards[i]; b.Controller == it.Controller && isCreature(b) {
			team = append(team, b)
		}
	}
	if self != nil {
		team = append(team, self)
	}
	if pp.TeamPumpPerCreature {
		pump.Power *= len(team)
		pump.Toughness *= len(team)
	}
	hasty := slices.Contains(pump.Keywords, "haste")
	var before, after []*protocol.CardView
	for _, b := range team {
		reaches := (pp.TeamPumpMinPower <= 0 || b.Power >= pp.TeamPumpMinPower) &&
			(pp.TeamPumpSubtype == "" || hasSubtypeWord(b, strings.ToLower(pp.TeamPumpSubtype)))
		if b.Tapped || hasKeyword(b, "defender") {
			continue
		}
		if b != self && !b.SummoningSick {
			before = append(before, b)
		}
		if !reaches {
			if b != self && !b.SummoningSick {
				after = append(after, b)
			}
			continue
		}
		pb := pumped(b, []*protocol.PurposeView{{Pump: &pump}})
		if hasty {
			pb.SummoningSick = false
		}
		if !pb.SummoningSick {
			after = append(after, pb)
		}
	}
	blockers := defenderBlockers(st, st.me)
	was := unblockedPower(st, st.me, before, blockers)
	now := unblockedPower(st, st.me, after, blockers)
	if now <= was {
		return 0, true
	}
	life := st.myEval.Life
	added := st.w.lifeLossCost(life, float64(now)) - st.w.lifeLossCost(life, float64(was))
	if now >= life && was < life {
		return added + cfg.CrackBackDeath, true
	}
	return added / float64(max(len(st.opps), 1)), true
}

// teamPumpOf is the purpose that declares spell c's team pump: one of
// the purposes it was cast with, or, for a creature spell, a triggered
// row that fires as it enters.
func teamPumpOf(c *protocol.CardView, it *protocol.StackItemView) *protocol.PurposeView {
	for _, p := range stackItemPurposes(c, it) {
		if p.TeamPump != nil {
			return p
		}
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.TeamPump != nil &&
			(r.Purpose.Fires == "" || r.Purpose.Fires == "self_enters") {
			return r.Purpose
		}
	}
	return nil
}

// reanimatedThreat is the body spell c (stack item it) returns from a
// graveyard under its caster's control: CreatureValue for a creature,
// permanentValue otherwise, times the caster's leader boost. False when
// it declares no reanimation of a card the view shows in a graveyard.
func (st *state) reanimatedThreat(cfg Config, c *protocol.CardView, it *protocol.StackItemView) (float64, bool) {
	cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
	v, ok := 0.0, false
	var terms *protocol.ReturnTermsView
	var returned []*protocol.CardView
	for _, ref := range it.Targets {
		if ref.Kind != "card" {
			continue
		}
		g := st.graveyard[ref.ID]
		if g == nil {
			continue
		}
		e := castEntryFor(c, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode})
		if e == nil || !e.Reanimates {
			continue
		}
		ok = true
		terms, returned = cmp.Or(terms, e.ReturnTerms), append(returned, g)
		if isCreature(g) {
			v += st.w.CreatureValue(g)
		} else {
			v += st.w.permanentValue(g)
		}
	}
	if ok && terms != nil {
		// #8543 (conditional_returns.go).
		v = st.threatUnderTerms(terms, it.Controller, returned, v)
		ok = v > 0
	}
	if !ok {
		return 0, false
	}
	return v * st.answerBoost(cfg, it.Controller), true
}
