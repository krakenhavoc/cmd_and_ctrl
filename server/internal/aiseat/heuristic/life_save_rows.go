package heuristic

import (
	"cmp"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_save_rows.go is Config.LifeRowsSaveFromLethal (#9177): an activated
// ability that declares a life gain keeps the bot alive, as
// DrawSavesFromLethal's cast does (attacker_save.go).
//
// On mkc-deep-clue-sea (seed 9100201, round 8) the bot was at 17 life with
// three Foods and three lands. The attackers it left unblocked dealt 18
// under Gisela's doubling. It passed at declare attackers, at declare
// blockers and after first strike, and died at -1: lifeGainSave read casts
// only, and incomingCombatDamage does not count the doubling.
//
// With the switch on, an offered activation that declares LifeGain is
// credited with shieldLethalSave when the life the bot is about to lose
// kills it and the gain is enough:
//
//   - THE LOSS is the combat damage coming at the bot once its blocks are
//     settled (blocksKnown), with the damage amplifiers on each hit
//     (incomingDamage) and the doublers aimed at the bot, plus the stack's
//     declared loss (LifeSaveReadsStack). After first strike it is what is
//     still to be dealt. A death by one commander's damage or by poison is
//     no life gain's to stop.
//   - SEVERAL ACTIVATIONS count together when one is not enough: offered
//     ones, on different permanents, that the bot's mana pays for. Only a
//     first step of the shortest such line is credited, so a Food is never
//     spent on a loss that all of them together don't outlive.
//   - ONE AT A TIME. While an item of the bot's own is on the stack above
//     whatever is about to hurt it, nothing is credited: the bot gets
//     priority again once that item resolves, and reads its new life
//     total then. So it never activates a second Food for a loss the
//     first one covers.

// lifeRowMaxSteps bounds the activations counted together.
const lifeRowMaxSteps = 12

// lifeRow is one offered activation that gains the bot life.
type lifeRow struct {
	key  string // the move's params
	gain int    // less the life it costs
	cost manaCost
	// spends is the permanents it taps or gives up.
	spends []string
	// taps is the source, when the row taps it: no mana from it then.
	taps string
}

// lifeRowSave reports whether activation m is a step of the shortest line
// of life gains that keeps the bot alive through what is about to kill it.
func (p *Policy) lifeRowSave(st *state, m legal.Move) bool {
	if !p.cfg.LifeRowsSaveFromLethal || m.Kind != legal.KindActivate {
		return false
	}
	if st.lifeSaves == nil {
		st.lifeSaves = p.lifeRowSaves(st)
	}
	return st.lifeSaves[string(m.Params)]
}

// lifeRowSaves is the offered activations lifeRowSave credits, by params.
func (p *Policy) lifeRowSaves(st *state) map[string]bool {
	out := map[string]bool{}
	if st.seat == nil || st.myEval == nil || st.myEval.CantLoseLife || st.seat.CantGainLife || st.seat.LifeTotalLocked {
		return out
	}
	var rows []lifeRow
	for _, m := range st.landChoices { // every offered move
		if r, ok := p.lifeRowOf(st, m); ok {
			rows = append(rows, r)
		}
	}
	if len(rows) == 0 || st.ownItemFirst() {
		return out
	}
	steps := make([]int, len(rows))
	best := 0
	for i := range rows {
		steps[i] = p.lifeRowSteps(st, rows, i)
		if steps[i] > 0 && (best == 0 || steps[i] < best) {
			best = steps[i]
		}
	}
	for i := range rows {
		if best > 0 && steps[i] == best {
			out[rows[i].key] = true
		}
	}
	return out
}

// lifeRowOf is offered move m as a lifeRow, when it is an activation of the
// bot's own permanent whose row declares a life gain.
func (p *Policy) lifeRowOf(st *state, m legal.Move) (lifeRow, bool) {
	if m.Kind != legal.KindActivate {
		return lifeRow{}, false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me || src.Unimplemented {
		return lifeRow{}, false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || row.Purpose == nil || row.Purpose.LifeGain <= 0 {
		return lifeRow{}, false
	}
	r := lifeRow{key: string(m.Params), gain: row.Purpose.LifeGain}
	if m.Cost != nil {
		r.gain -= m.Cost.Life
	}
	if r.gain <= 0 {
		return lifeRow{}, false
	}
	r.cost, _ = p.sinkCost(st, m)
	r.spends = slices.Concat(ap.SacrificeIDs, ap.ExilePermanentIDs, ap.ReturnIDs, ap.TapIDs)
	if row.TapCost || row.SacrificeSelf || row.LoyaltyCost != nil {
		r.spends = append(r.spends, src.InstanceID)
	}
	if row.TapCost {
		r.taps = src.InstanceID
	}
	return r, true
}

// lifeRowSteps is how many of rows, rows[first] made first, outlive the
// loss, 0 when no line found does. The rest are tried biggest gain first
// and then most life per mana first, and the shorter line is kept.
func (p *Policy) lifeRowSteps(st *state, rows []lifeRow, first int) int {
	perMana := func(r lifeRow) float64 { return float64(r.gain) / float64(max(r.cost.total(), 1)) }
	best := 0
	for _, order := range []func(a, b lifeRow) int{
		func(a, b lifeRow) int { return cmp.Compare(b.gain, a.gain) },
		func(a, b lifeRow) int { return cmp.Compare(perMana(b), perMana(a)) },
	} {
		line := slices.Clone(rows)
		slices.SortStableFunc(line, order)
		line = append([]lifeRow{rows[first]}, line...)
		if n := p.lifeLine(st, line); n > 0 && (best == 0 || n < best) {
			best = n
		}
	}
	return best
}

// lifeLine makes the rows of line in order, each as often as its cost
// allows, and returns how many it took to outlive the loss, 0 when they
// don't.
func (p *Policy) lifeLine(st *state, line []lifeRow) int {
	mm := p.manaModel(st)
	mm.skip = map[string]bool{}
	gone := map[string]bool{}
	var paid []manaCost
	gain, n := 0, 0
	for i, r := range line {
		for n < lifeRowMaxSteps {
			if slices.ContainsFunc(r.spends, func(id string) bool { return gone[id] }) {
				break
			}
			skip := mm
			skip.skip = map[string]bool{}
			for id := range mm.skip {
				skip.skip[id] = true
			}
			if r.taps != "" {
				skip.skip[r.taps] = true
			}
			// The first is on offer, so it is paid for whatever the model says.
			if n > 0 && !paysAll(st.manaAvailable(skip), append(slices.Clone(paid), r.cost)) {
				break
			}
			mm = skip
			paid = append(paid, r.cost)
			for _, id := range r.spends {
				gone[id] = true
			}
			gain += r.gain
			n++
			if !p.lossAhead(st, gone, 0) {
				return 0 // nothing to outlive
			}
			if !p.lossAhead(st, gone, gain) {
				return n
			}
			if i == 0 {
				break // the rest of line holds it again
			}
		}
	}
	return 0
}

// paysAll reports whether units pay every cost, in order.
func paysAll(units []manaUnit, costs []manaCost) bool {
	units = slices.Clone(units)
	for i, c := range costs {
		var later []manaUnit
		for _, l := range costs[i+1:] {
			later = append(later, l.colored...)
		}
		var ok bool
		if units, ok = payMana(units, c, later); !ok {
			return false
		}
	}
	return true
}

// lossAhead reports whether what is about to happen kills the bot with gain
// more life, the permanents in gone no longer there to absorb a trampler.
func (p *Policy) lossAhead(st *state, gone map[string]bool, gain int) bool {
	loss := 0
	if p.cfg.LifeSaveReadsStack {
		loss = st.stackLossAtMe()
	}
	if (st.step == "first_strike_damage" && !st.myTurn) || st.blocksKnown(p.cfg.EvasiveAttackSave) {
		dmg, otherwise := st.combatLossAhead(gone)
		if otherwise {
			return true
		}
		loss += dmg
	}
	return loss > 0 && loss >= st.myEval.Life+gain
}

// combatLossAhead is the life the combat damage still to be dealt takes
// from the bot, amplifiers counted, and whether that combat kills it
// another way: 21 from one commander, or poison.
func (st *state) combatLossAhead(gone map[string]bool) (loss int, otherwise bool) {
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	firstDone := st.step == "first_strike_damage"
	wasBlocked := st.blockedThisCombat()
	incoming, halves := st.incomingAmps(), false
	for _, a := range st.ampsOf(st.me) {
		halves = halves || a.HalvesTaken
	}
	poison := 0
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if !st.atUs(a.AttackingTarget) || st.leavesCombat(a.InstanceID) {
			continue
		}
		hits := 1
		if hasKeyword(a, "double strike") {
			hits = 2
		}
		if firstDone {
			hits--
			if hits == 0 && !hasKeyword(a, "first strike") {
				hits = 1
			}
		}
		absorbs := 0
		if blockers := blockersOn(st, a.InstanceID); len(blockers) > 0 || wasBlocked[a.InstanceID] {
			// A blocked creature stays blocked.
			if !hasKeyword(a, "trample") {
				continue
			}
			for _, b := range blockers {
				if !gone[b.InstanceID] {
					absorbs += max(b.Toughness, 0)
				}
			}
		}
		dealt := 0
		for ; hits > 0; hits-- {
			d := combatPower(a)
			soaked := min(max(d, 0), absorbs)
			absorbs -= soaked
			if d -= soaked; d <= 0 {
				continue
			}
			dealt += st.incomingDamage(a, d, incoming[a.Controller], halves) * st.damageToMeFactor()
			poison += toxic(a)
		}
		if hasKeyword(a, "infect") {
			poison += dealt
		} else {
			loss += dealt * lifeLossTimes(st, st.me, []*protocol.CardView{a}, nil)
		}
		if a.IsCommander && dealt > 0 && st.seat.CommanderDamage[a.InstanceID]+dealt >= cmdrLethal {
			otherwise = true
		}
	}
	return loss, otherwise || (poison > 0 && st.seat.Poison+poison >= st.poisonLimit())
}

// blockedThisCombat is the attackers the log shows blocked this combat. An
// attacker whose blocker has died is still blocked, and nothing else on the
// view says so.
func (st *state) blockedThisCombat() map[string]bool {
	out := map[string]bool{}
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Kind == protocol.LogStep && e.Step != "declare_blockers" && e.Step != "first_strike_damage" {
			break
		}
		if e.Kind == protocol.LogBlock && e.Target != "" {
			out[e.Target] = true
		}
	}
	return out
}

// ownItemFirst reports whether an item of the bot's own on the stack
// resolves before every item there that hurts it, so that priority comes
// back before the loss does.
func (st *state) ownItemFirst() bool {
	// The view lists the stack bottom first.
	for i := len(st.view.StackItems) - 1; i >= 0; i-- {
		it := &st.view.StackItems[i]
		if it.Controller == st.me {
			return true
		}
		if st.itemLossAtMe(it) > 0 {
			return false
		}
	}
	return false
}
