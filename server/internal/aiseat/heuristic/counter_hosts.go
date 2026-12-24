package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_hosts.go is #7618's Config.PriceCounterHosts: a free placement
// of +1/+1 counters goes on the bot's creature that they do the most on.
//
// Three prompts put the counters on the wrong creature:
//
//   - "You may put two +1/+1 counters on a creature you control" (Agitator
//     Ant, free_value.go) priced every creature the same, so the first
//     listed won: a 1/1 Squirrel over Mycoloth (judged-e950a20d-1124-s1),
//     Stella Lee over a 7/7 flier (judged-d09313f1-1825-s1).
//   - A trigger's pick kept the flat price when a word anywhere in the
//     prompt read as removal: the "fight" in Fight Rigging's own name
//     (judged-ee4b6db0-987-s0). Betor's "then return a creature card"
//     (judged-0d62238d-1811-s2) read so too, and its counters' clause is
//     now declared Beneficial.
//   - Any other counter pick went by the size of the body the creature
//     already had, whatever its abilities did with a counter
//     (judged-5faebc87-1510-s3).
//
// With the switch each creature is priced by what the counters add there
// (counterHostGain): the growth, as attach_host.go prices an attachment's
// lasting pump (half the power on a creature blockers stop, more on the
// commander), lifelink's share of the power, a kill this turn, and what
// its triggered rows do with the counters. What it is already is a small
// tiebreak, for the counters stay only as long as it does. The gain ranks
// the bot's own creatures only: they all still come before an opponent's,
// and whether to take an optional gift is priced as before.

const (
	// counterBodyShare is the tiebreak's share of the host's own body,
	// itself capped at counterBodyCap as own_pick_gain.go caps it.
	counterBodyShare = 0.1
	counterBodyCap   = 10
	// counterLifelinkShare is the extra credit for power on a lifelinker.
	counterLifelinkShare = 0.25
)

// putsCountersOnPick reports whether ch asks where a trigger's +1/+1
// counters go among creatures that may be the bot's: a clause the catalog
// declares Beneficial, #7098's undeclared one, or a pick among the bot's
// own creatures (#6895), whose prompt speaks of +1/+1 counters as
// own_pick_gain.go reads it. Only the last is held back by a word that
// moves or hurts the pick, and the source's own name is not one: Fight
// Rigging fights nothing.
func (st *state) putsCountersOnPick(cfg Config, ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil || ch.PickTarget.Harmful || landOnlyPick(cfg, ch) {
		return false
	}
	text := st.ownPickText(ch)
	if src := st.bf[ch.Source]; src != nil && src.Name != "" {
		text = strings.ReplaceAll(text, strings.ToLower(src.Name), "")
	}
	if !strings.Contains(text, "+1/+1 counter") {
		return false
	}
	for _, w := range protectWords {
		if strings.Contains(text, w) {
			return false
		}
	}
	if ch.PickTarget.Beneficial || st.undeclaredCounterPick(cfg, ch) {
		return cfg.PriceBeneficialPicks
	}
	return cfg.PriceOwnPickGain && st.ownPickAllMine(ch) && !ownPickMovesOrHurts(text)
}

// counterHostGain is what n +1/+1 counters add to the bot's creature c.
func (p *Policy) counterHostGain(st *state, c *protocol.CardView, n int) float64 {
	if c == nil || !isCreature(c) || c.CantHaveCounters || sagaLeaving(c) {
		return 0
	}
	n *= st.counterMultiplier()
	v := counterBodyShare * min(st.w.CombatValue(c), counterBodyCap)
	if !st.powerAlreadyLethal(c) {
		pump := protocol.PumpView{Power: n, Toughness: n}
		grow := st.attachLastingGain(attachGrant{pump: pump}, c)
		if hasKeyword(c, "lifelink") {
			grow += counterLifelinkShare * st.w.Power * float64(n)
		}
		v += grow * st.w.restrictionDiscount(c)
		if _, lethal := p.pumpAttackGain(st, c, &pump); lethal {
			v += p.cfg.LethalBonus
		}
	}
	return v + st.counterRowsGain(p.cfg, c, n)
}

// counterRowsGain is what c's own triggered rows do with n +1/+1 counters
// put on it: one firing of a row that fires on them (counters_on_self),
// unless it is once a turn and has fired, and a token for each on every
// firing of a row that counts them (tokens_counted), over engineTurns for
// an upkeep's.
func (st *state) counterRowsGain(cfg Config, c *protocol.CardView, n int) float64 {
	if c.Unimplemented {
		return 0
	}
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		pp := r.Purpose
		if pp == nil {
			continue
		}
		if pp.Fires == "counters_on_self" {
			if !pp.OncePerTurn || !st.triggeredThisTurn(c.InstanceID, r.Label) {
				v += st.firingValue(cfg, pp) + st.declaredTokenBodies(cfg, pp)
			}
			continue
		}
		if pp.TokensCounted == "source_plus_one_counters" {
			firings := 1
			if pp.Fires == "your_upkeep" {
				firings = engineTurns
			}
			v += cfg.TokenWeight * float64(n*firings)
		}
	}
	return v
}

// triggeredThisTurn reports whether the log shows the row label of
// permanent id triggering this turn. A row's label is its summary without
// the card's name, which the log's keeps. The log is the view's recent
// tail, so a trigger that has left it reads as none.
func (st *state) triggeredThisTurn(id, label string) bool {
	turn := st.view.Turn.Seq
	label = strings.ToLower(label)
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		if e.Turn == turn && e.Kind == protocol.LogTrigger && e.CardID == id && strings.HasSuffix(strings.ToLower(e.Label), label) {
			return true
		}
	}
	return false
}

// counterHostPickValue prices a trigger's pick of the creatures its +1/+1
// counters go on, on beneficial_pick.go's scale. ok is false for any
// other pick, and when the bot has no creature on offer they help.
func (p *Policy) counterHostPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceCounterHosts || !st.putsCountersOnPick(p.cfg, ch) {
		return 0, false
	}
	// The prompt does not carry how many counters there are. One ranks the
	// creatures: the growth and the tokens counted both go by the counter.
	const n = 1
	best := 0.0
	for _, id := range ch.PickTarget.Cards {
		if c := st.bf[id]; c != nil && c.Controller == st.me {
			best = max(best, p.counterHostGain(st, c, n))
		}
	}
	if best <= 0 {
		return 0, false
	}
	repeats := p.beneficialRepeats(st, ch.Source)
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		switch {
		case t.Kind != "card" || c == nil:
			return 0, false
		case c.Controller != st.me:
			v -= p.cfg.OwnPermanentTarget + ownPickTie(p.cfg, st.w.CreatureValue(c))
		case repeats[t.ID] >= beneficialRepeatLimit:
			v += p.cfg.OwnPermanentTarget / 4
		default:
			v += p.cfg.OwnPermanentTarget * (1 + p.counterHostGain(st, c, n)/best/2)
		}
	}
	return v, true
}

// counterGiftShortfall is how much less n counters add to c than to the
// best creature the own_permanents prompt offers, zero for the best, so
// the gift itself keeps the price free_value.go gives it.
func (p *Policy) counterGiftShortfall(st *state, ch *protocol.PendingChoiceView, c *protocol.CardView, n int) float64 {
	if !p.cfg.PriceCounterHosts {
		return 0
	}
	mine := p.counterHostGain(st, c, n)
	best := mine
	for i := range ch.Options {
		if o := st.bf[ch.Options[i].InstanceID]; o != nil && o.Controller == st.me {
			best = max(best, p.counterHostGain(st, o, n))
		}
	}
	return best - mine
}
