package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_mana_rock.go is Config.RockKeepsRampTarget (#8120): when a mana
// rock is paid for in the bot's own main phase, the sources the card it
// ramps into needs are kept out of the rock's payment.
//
// A turn plan (ADR 0136) casts the rock first and the card it ramps
// into after it: "Mind Stone → Bello". ManaKeep is priced before the
// window's moves exist, so it cannot read the plan, and keep_mana.go's
// reserve missed the second member three ways. It reads the hand only,
// so a commander in the command zone is never reserved. It reserves the
// held instants and then the cheaper cards first, so Brainstorm's Island
// or Talisman of Impulse's {2} came before the plan's member. And a
// reserve must leave the cast payable from today's sources, so it cannot
// count the rock's own mana: Bello's {1}{R}{G} and Mind Stone's {2} are
// five mana from four sources. Seeds 10010000, 10010300, 10010305 and
// 10010500 tapped the only Mountain, red source or Forest for the rock
// and never cast the second member.
//
// With the switch on, a rock's reserve starts with its ramp targets: the
// sorcery-speed cards in hand with a mana cost and no {X}, and the bot's
// commanders in the command zone at their tax, costliest first (between
// two that cost the same, the one with more coloured symbols, whose
// sources are scarcer, then a commander, then the hand's order), each one whose cost, less what the rock makes, the sources
// left after the rock pay. The rock's mana
// pays the target's generic first and then a coloured symbol it makes.
// The targets' sources are priced from keepRampPrice down, above every held
// instant's reserve: the plan that casts the rock first spends this
// turn's mana on the target, not on holding mana up. Nothing changes
// for a cast that is not a rock, outside the bot's own main phase, or
// when no target fits.

// keepRampPrice ranks a rock's ramp target above every held card's
// reserve (keepHeldPrice) and below the refund lock (keepRefundPrice).
const keepRampPrice = 4.5

// keepRamp is one card a rock may ramp into: its instance ID and its
// cost, a commander's with its tax.
type keepRamp struct {
	id        string
	cost      manaCost
	commander bool
}

// rockRampTargets reads, for the bot's own main phase, the rocks in hand
// (each with the units it makes once it resolves) and the cards they may
// ramp into, costliest first. Both are empty outside the bot's own main
// phase.
func (st *state) rockRampTargets(mm manaModel) (map[string][]manaUnit, []keepRamp) {
	if !st.myTurn || !st.sorcerySpeed || st.seat == nil {
		return nil, nil
	}
	rocks := map[string][]manaUnit{}
	var ramps []keepRamp
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if isLand(c) || c.ManaCost == "" {
			continue
		}
		if units := rockUnits(c, mm); len(units) > 0 {
			rocks[c.InstanceID] = units
		}
		if isType(c, "instant") || costHasX(c.ManaCost) {
			continue
		}
		if cost := parseManaCost(c.ManaCost, 0); cost.total() > 0 {
			ramps = append(ramps, keepRamp{id: c.InstanceID, cost: cost})
		}
	}
	if len(rocks) == 0 {
		return nil, nil
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		if !c.IsCommander || c.ManaCost == "" || costHasX(c.ManaCost) {
			continue
		}
		cost := parseManaCost(c.ManaCost, 0)
		cost.generic += 2 * st.seat.CommanderCasts[c.InstanceID]
		ramps = append(ramps, keepRamp{id: c.InstanceID, cost: cost, commander: true})
	}
	sort.SliceStable(ramps, func(i, j int) bool {
		if a, b := ramps[i].cost.total(), ramps[j].cost.total(); a != b {
			return a > b
		}
		if a, b := len(ramps[i].cost.colored), len(ramps[j].cost.colored); a != b {
			return a > b
		}
		return ramps[i].commander && !ramps[j].commander
	})
	return rocks, ramps
}

// rockUnits is the mana a card in hand makes once it resolves when it is
// a mana rock the plan counts (castAddsMana): a noncreature permanent, or
// a hasty creature, with a mana ability that costs no mana. Nil
// otherwise.
func rockUnits(c *protocol.CardView, mm manaModel) []manaUnit {
	if isCreature(c) && !hasKeyword(c, "haste") {
		return nil
	}
	for _, src := range castAddsMana(c, purposeSet{}, mm) {
		if src.input == 0 {
			return src.units
		}
	}
	return nil
}

// lessRockMana is cost with the rock's units spent on it: its generic
// first, then any coloured symbol a spare unit pays.
func lessRockMana(cost manaCost, units []manaUnit) manaCost {
	out := manaCost{generic: cost.generic, admits: cost.admits}
	spare := units
	if n := min(out.generic, len(spare)); n > 0 {
		out.generic -= n
		spare = spare[n:]
	}
	for _, sym := range cost.colored {
		paid := false
		for i, u := range spare {
			if u&sym&manaAny != 0 {
				spare = append(spare[:i:i], spare[i+1:]...)
				paid = true
				break
			}
		}
		if !paid {
			out.colored = append(out.colored, sym)
		}
	}
	return out
}

// reserveRampTargets is the reserve's first step for a rock (spell):
// each ramp target in turn, costliest first, whose cost less the rock's
// mana the free sources pay while the rock's own cost stays payable from
// the rest. Each one reserved marks its sources taken and prices them in
// out, a keepHeldStep below the one before and never down to a held
// card's price. It returns the IDs reserved (nil when spell is no rock).
//
// Every target that fits is reserved, not only the first: Kamber, the
// Plunderer {3}{B} and Atsushi, the Blazing Sky {2}{R}{R} cost the same,
// and keeping only Kamber's Swamp left Atsushi's two red sources to the
// rock (seed 10010300).
func (k *manaKeep) reserveRampTargets(spell string, cast manaCost, castColours manaUnit, taken map[int]bool, out map[string]float64) map[string]bool {
	units, ok := k.rocks[spell]
	if !ok {
		return nil
	}
	reserved := map[string]bool{}
	v := keepRampPrice
	for _, t := range k.ramps {
		if t.id == spell {
			continue
		}
		need := lessRockMana(t.cost, units)
		if need.total() == 0 {
			continue
		}
		pick, ok := k.payWith(need, taken, castColours, true)
		if !ok {
			continue
		}
		after := make(map[int]bool, len(taken)+len(pick))
		for i := range taken {
			after[i] = true
		}
		for _, p := range pick {
			after[p.idx] = true
		}
		if _, ok := k.payWith(cast, after, 0, true); !ok {
			continue
		}
		for _, p := range pick {
			taken[p.idx] = true
			out[k.sources[p.idx].id] = v
		}
		reserved[t.id] = true
		v = max(v-keepHeldStep, keepHeldPrice+keepHeldStep)
	}
	return reserved
}
