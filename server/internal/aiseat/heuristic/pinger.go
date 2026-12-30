package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pinger.go — #6610: a pinger's damage is a piece of the kill.
//
// Walking Ballista's "Remove a +1/+1 counter from this creature: It
// deals 1 damage to any target" was offered in 99 windows of 24 logged
// games and never used: aimed at a player it is priced at what the
// counter it spends is worth, so it lost every window, the ones where
// its counters were the last points of an opponent's life included.
// And the kill search (lethal_search.go) counted casts only.
//
// A ping row is an activated row of the bot's own that declares damage
// (or life loss) to its target, costs no mana, life or energy, and is
// paid with counters from its own source (once per counter), a tap of
// an untapped source that may tap (once), or both. With Config.PingKills:
//
//   - In any window the bot holds priority, when its pings alone reach
//     an opponent's life (pingFinish), or, in its own combat after
//     blockers are declared, the pings and the damage its unblocked
//     attackers will deal, it pings that opponent: the next window
//     asks again until the seat is dead. A blocked Ballista pings
//     before it dies.
//   - The kill search counts the pings as damage to one seat, the one
//     closest to dead, with the pingers that pay with their counters
//     kept out of the attack (a Ballista that pings its counters away
//     has no power left to swing with).
//   - A free sacrifice outlet that pings (Goblin Bombardment's
//     "Sacrifice a creature: 1 damage to any target") drains its target
//     once for each creature the drain line sacrifices to it
//     (death_drain.go).

// pingSource is one ping row on the bot's battlefield: what one
// activation deals, how many activations its cost allows now, and
// whether it spends the source's counters (a pinger that then cannot
// attack).
type pingSource struct {
	src      *protocol.CardView
	index    int
	damage   int
	times    int
	counters bool
}

// pingEntry is the damage one activation of row deals to a player it
// targets, from the row's declared target entry; zero when the row
// declares none or cannot target a player.
func pingEntry(row *protocol.ActivatedAbilityView) int {
	if row == nil || row.Purpose == nil {
		return 0
	}
	switch row.TargetMode {
	case "any", "player", "opponent", "":
	default:
		return 0
	}
	if row.LegalTargets != nil && len(row.LegalTargets.Players) == 0 {
		return 0
	}
	e := entryAt(row.Purpose, 0)
	if e == nil {
		return 0
	}
	return e.Damage + e.LifeLoss
}

// pingTimes is how many times row of src can be activated now for free:
// its counters over the counters one activation removes, or one tap.
// Zero for a row that costs mana, life, energy, loyalty, a sacrifice or
// anything else, or that cannot be activated now.
func pingTimes(src *protocol.CardView, row *protocol.ActivatedAbilityView) (times int, counters bool) {
	if row.ManaCost != "" || row.LifeCost != 0 || row.EnergyCost != 0 || row.EnergyCostX || row.LoyaltyCost != nil ||
		row.SacrificeSelf || row.SacrificeLabel != "" || row.MillCost != 0 || row.Exhausted || row.OnceUsed ||
		row.CantActivate != "" || row.ConditionUnmet || row.TimingClosed || row.SorcerySpeed {
		return 0, false
	}
	if row.CounterCostAmong || row.CounterCostVariable || row.CounterCostAdd != 0 {
		return 0, false
	}
	n := -1
	if row.CounterCostN > 0 {
		if !row.CounterCostSelf || row.CounterCostKind == "" {
			return 0, false
		}
		n = src.Counters[row.CounterCostKind] / row.CounterCostN
		counters = true
	}
	if row.TapCost {
		if src.Tapped || src.ActivationSick() {
			return 0, false
		}
		if n < 0 || n > 1 {
			n = 1
		}
	}
	if n < 0 {
		// Free and untapped: nothing bounds it, and nothing like it is
		// in the catalog; leave it to the ordinary price.
		return 0, false
	}
	return n, counters
}

// pingSources is the bot's ping rows, when Config.PingKills.
func (p *Policy) pingSources(st *state) []pingSource {
	if !p.cfg.PingKills || st.view == nil {
		return nil
	}
	var out []pingSource
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for j := range c.ActivatedAbilities {
			row := &c.ActivatedAbilities[j]
			d := pingEntry(row)
			if d <= 0 {
				continue
			}
			if n, counters := pingTimes(c, row); n > 0 {
				out = append(out, pingSource{src: c, index: row.Index, damage: d, times: n, counters: counters})
			}
		}
	}
	return out
}

// pingTotal is the damage the bot's pings deal one player, and the
// creatures whose counters pay for them.
func pingTotal(srcs []pingSource) (total int, spent map[string]bool) {
	for _, s := range srcs {
		total += s.damage * s.times
		if s.counters && isCreature(s.src) {
			if spent == nil {
				spent = map[string]bool{}
			}
			spent[s.src.InstanceID] = true
		}
	}
	return total, spent
}

// pingFinish is the ping that starts or continues a kill the bot's pings
// make now: an opponent whose life the pings reach, with the damage its
// unblocked attackers will deal in its own combat after blocks.
func (p *Policy) pingFinish(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	srcs := p.pingSources(st)
	total, spent := pingTotal(srcs)
	if total <= 0 {
		return aiseat.Decision{}, false
	}
	blocked := st.myTurn && (st.step == "declare_blockers" || st.step == "first_strike_damage")
	var target *SeatEval
	need := 0
	for _, o := range st.opps {
		// #9869 (star_ally_face.go): no ping kill at a Star ally of
		// convenience.
		if o.Eliminated || o.Life <= 0 || o.CantLoseLife || st.starSparesFace(p.cfg, o.ID) {
			continue
		}
		n := o.Life
		if blocked {
			n -= unblockedAttackDamage(st, o, spent)
		}
		// data180: the pings already on the stack at o resolve first.
		// When they take its last life, a ping more is wasted: seed
		// 18010202 put all eleven of a Ballista's counters on the stack
		// at a seat on 4, and seven were countered on resolution.
		if pending := pendingPings(st, srcs, o.ID); pending > 0 {
			if pending >= n {
				continue
			}
			n -= pending
		}
		if n <= total && (target == nil || n < need) {
			target, need = o, n
		}
	}
	if target == nil {
		return aiseat.Decision{}, false
	}
	best, bestRank := -1, 0
	for i := range moves {
		m := moves[i]
		if m.Kind != legal.KindActivate {
			continue
		}
		cp := decode[activateParams](m.Params)
		if len(cp.Targets) != 1 || cp.Targets[0].Kind != "player" || cp.Targets[0].ID != target.ID {
			continue
		}
		for _, s := range srcs {
			if s.src.InstanceID != cp.SourceCardID || s.index != cp.AbilityIndex {
				continue
			}
			// Counters first: a tap pinger may still have a use.
			r := 1
			if s.counters {
				r = 0
			}
			if best < 0 || r < bestRank {
				best, bestRank = i, r
			}
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	name := target.ID
	for _, s := range st.view.Seats {
		if s.ID == target.ID {
			name = s.Name
		}
	}
	return aiseat.Decision{
		Index:  best,
		Reason: fmt.Sprintf("ping kill: %d from pings for %s's last %d", total, name, need),
	}, true
}

// pendingPings is the damage the bot's ping activations already on the
// stack deal seat: each copy of a ping row of srcs aimed at it.
func pendingPings(st *state, srcs []pingSource, seat string) int {
	n := 0
	for _, s := range srcs {
		if row := activatedRow(s.src, s.index); row != nil {
			n += s.damage * st.ownCopiesOnStack(s.src, row, seat)
		}
	}
	return n
}

// unblockedAttackDamage is what the bot's attackers at def that no
// creature blocks deal it, the pingers spent on pings left out.
func unblockedAttackDamage(st *state, def *SeatEval, spent map[string]bool) int {
	blocked := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.BlockingTarget != "" {
			blocked[c.BlockingTarget] = true
		}
		for _, a := range c.BlockingTargets {
			blocked[a] = true
		}
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.AttackingTarget != def.ID || spent[c.InstanceID] {
			continue
		}
		if blocked[c.InstanceID] && !hasKeyword(c, "trample") {
			continue
		}
		if hasKeyword(c, "infect") {
			continue
		}
		n += combatDamage(c)
	}
	return n
}

// outletPing is what one activation of a free sacrifice outlet of c
// deals a player it targets: Goblin Bombardment's 1.
func outletPing(c *protocol.CardView) int {
	if c == nil || c.Unimplemented {
		return 0
	}
	best := 0
	for i := range c.ActivatedAbilities {
		row := &c.ActivatedAbilities[i]
		if row.SacrificeLabel == "" || row.ManaCost != "" || row.TapCost || row.LifeCost != 0 {
			continue
		}
		best = max(best, pingEntry(row))
	}
	return best
}
