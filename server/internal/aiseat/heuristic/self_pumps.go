package heuristic

import (
	"slices"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// self_pumps.go — #9101: a creature's own repeatable activated pump in the
// all-in kill check and in the crack-back (Config.ActivatedSelfPumps).
//
// #7058 (activated_pumps_kill.go) put the bot's activated team pumps in
// the kill check, and #7546 (crack_back_growth.go) put an opponent's in
// the crack-back. Both read Purpose.TeamPump. A row that pumps only its
// own source declares Purpose.Pump instead: Shivan Dragon's "{R}: This
// creature gets +1/+0 until end of turn", a shade's +1/+1. Neither read
// counted it. In bot251's heads-up Standard games (seed 25100007, round
// 9) Goblin Rush sat on 4 with an untapped Shivan Dragon and three open
// Mountains, against a seat on 6 with no flier or reach blocker. The kill
// check saw 5 power and kept the Dragon home. A round earlier the other
// seat had raced into that Dragon on "crack-back 5 < my 6" while its
// controller had six lands.
//
// The kill side. From the beginning of combat to the declare-blockers
// step on the bot's own turn, the window #7058 uses, when no team pump
// already takes the mana, the kill check also tries each attacker of the
// bot's with a self pump as if it took every activation the open mana
// pays for (selfPumpSwings). The swing kills when any one of those does.
// That is a lower bound: the pump is activated after blocks
// (unblocked_pump.go, #7797), on whichever attacker got through, so the
// defender can't block in a way that beats every fixed choice of pumper.
// The mana is the untapped noncreature sources, since a mana creature
// may be in the swing, and an activation needs a source of each colour
// its cost names.
//
// The crack-back side. An opposing creature's self pump is a growth row
// in activatedGrown, priced as times × power for that one creature, with
// growthTimes's count of what the seat pays on its next turn. The best
// row wins, as before, whether it pumps the team or one creature.
//
// Left out on both sides: a row with X, a hybrid or other non-WUBRG
// symbol, a cost beyond mana, sorcery speed, and a row the engine says is
// spent or barred.

// selfPumpRow reports whether ab is a repeatable self pump with power
// paid with mana alone, and its cost.
func selfPumpRow(ab *protocol.ActivatedAbilityView) (string, bool) {
	if ab == nil || ab.Purpose == nil || ab.Purpose.Pump == nil || ab.Purpose.Pump.Power <= 0 || ab.Purpose.TeamPump != nil {
		return "", false
	}
	if ab.TapCost || ab.SacrificeSelf || ab.LifeCost > 0 || ab.EnergyCost > 0 || ab.DiscardCostN > 0 ||
		ab.CounterCostN > 0 || ab.CrewCost > 0 || ab.MillCost > 0 || ab.SorcerySpeed {
		return "", false
	}
	if ab.LoyaltyCost != nil || ab.Exhausted || ab.PowerUpUsed || ab.OnceUsed || ab.CantActivate != "" || ab.BoastBlocked != "" || ab.ConditionUnmet {
		return "", false
	}
	cost := ab.ManaCost
	if ab.ChargedManaCost != nil {
		cost = *ab.ChargedManaCost
	}
	if cost == "" || strings.Contains(cost, "X") {
		return "", false
	}
	return cost, true
}

// selfPumpTimes is how many times mana from sources pays cost: the total
// over the cost's mana value, and for each colour the cost names, the
// sources of that colour over its pips. 0 for a symbol it can't read.
func selfPumpTimes(cost string, sources []*protocol.CardView) int {
	pips := map[string]int{}
	mv := 0
	for _, sym := range manaSymbols(cost) {
		if n, err := strconv.Atoi(sym); err == nil {
			mv += n
			continue
		}
		switch sym {
		case "W", "U", "B", "R", "G":
			pips[sym]++
			mv++
		default:
			return 0
		}
	}
	if mv <= 0 {
		return 0
	}
	total := 0
	of := map[string]int{}
	for _, c := range sources {
		n := repeatableMana(c)
		total += n
		for col := range producedColors(c) {
			of[col] += n
		}
	}
	times := total / mv
	for col, k := range pips {
		times = min(times, of[col]/k)
	}
	return times
}

// selfPumpGain is the power and toughness c gains from its best self pump
// row paid with sources, and the row's keywords; zero when it has none.
func selfPumpGain(c *protocol.CardView, sources []*protocol.CardView) (power, toughness int, keywords []string) {
	for j := range c.ActivatedAbilities {
		ab := &c.ActivatedAbilities[j]
		cost, ok := selfPumpRow(ab)
		if !ok {
			continue
		}
		n := selfPumpTimes(cost, sources)
		if n <= 0 {
			continue
		}
		if p := n * ab.Purpose.Pump.Power; p > power {
			power, toughness, keywords = p, n*ab.Purpose.Pump.Toughness, ab.Purpose.Pump.Keywords
		}
	}
	return power, toughness, keywords
}

// openNoncreatureSources is the bot's untapped noncreature permanents
// that make mana.
func (st *state) openNoncreatureSources() []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && !c.Tapped && !isCreature(c) && repeatableMana(c) > 0 {
			out = append(out, c)
		}
	}
	return out
}

// selfPumpSwings is attackers, then one copy of it for each of the bot's
// attackers with a self pump, that attacker pumped by every activation
// the bot's open mana pays for. Only attackers itself outside the window
// or with a team pump on offer. Copies: the view is not touched.
func (st *state) selfPumpSwings(attackers []*protocol.CardView) [][]*protocol.CardView {
	out := [][]*protocol.CardView{attackers}
	if st == nil || !st.selfPumps || !st.myTurn || len(attackers) == 0 {
		return out
	}
	switch st.step {
	case "begin_combat", "declare_attackers", "declare_blockers":
	default:
		return out
	}
	if pump, _ := st.activatedPumpsNow(); pump != nil {
		return out
	}
	sources := st.openNoncreatureSources()
	if len(sources) == 0 {
		return out
	}
	for i, a := range attackers {
		if a.Controller != st.me {
			continue
		}
		pw, tg, kw := selfPumpGain(a, sources)
		if pw <= 0 {
			continue
		}
		cp := *a
		cp.Power += pw
		cp.Toughness += tg
		if len(kw) > 0 {
			cp.Abilities = append(slices.Clone(a.Abilities), kw...)
		}
		sw := slices.Clone(attackers)
		sw[i] = &cp
		out = append(out, sw)
	}
	return out
}

// selfPumpGrowth is the best self pump among theirs, seat's attackers on
// its next turn: the attacker's index, the power it adds, and its
// toughness and keywords. -1 when none has one.
func (st *state) selfPumpGrowth(seat string, theirs []*protocol.CardView, gone []map[string]bool) (idx, power, toughness int, keywords []string) {
	idx = -1
	if !st.selfPumps {
		return idx, 0, 0, nil
	}
	for i, c := range theirs {
		src := st.bf[c.InstanceID]
		if src == nil || src.Controller != seat || slices.ContainsFunc(gone, func(m map[string]bool) bool { return m[src.InstanceID] }) {
			continue
		}
		for j := range src.ActivatedAbilities {
			ab := &src.ActivatedAbilities[j]
			if _, ok := selfPumpRow(ab); !ok {
				continue
			}
			n := st.growthTimes(seat, src, ab, gone)
			if p := n * ab.Purpose.Pump.Power; p > power {
				idx, power, toughness, keywords = i, p, n*ab.Purpose.Pump.Toughness, ab.Purpose.Pump.Keywords
			}
		}
	}
	return idx, power, toughness, keywords
}
