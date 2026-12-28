package heuristic

import (
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_edict_engine.go is Config.PriceOwnEdictEngines (#9281): the bot's own
// permanent that makes each opponent sacrifice a creature whenever one of
// its creatures dies (Grave Pact, Dictate of Erebos, Butcher of Malakir) is
// priced by the creatures its first few deaths take.
//
// In round 11's judged games Grave Pact was offered 21 times at a flat 1.40
// and never cast. At seed 11410103, round 5, the bot had Teysa Karlov and two
// more creatures, the opponents had 6, 4 and 2, and it cast Read the Bones.
// edictEngineCost (#6696) already priced an OPPONENT's Grave Pact by what it
// takes from the bot. This is the same sum from the other side:
//
//   - each edict row is one edict for each death it sees, once more for every
//     death_extra_triggers the bot controls (Teysa Karlov);
//   - the deaths are the bot's cheapest creatures, up to edictDeathCap. Its
//     commander and a death-trigger doubler are not among them, as neither is
//     fodder: with Teysa Karlov alone on the board, Dictate of Erebos has
//     nothing to feed on yet. A board with no other creature has no price;
//   - each opponent gives up its cheapest creatures first. A token is
//     TokenLossShare of its body, as it is in combat, so tokens go first and
//     an opponent with nothing else loses little. A teammate is no opponent
//     (st.opps); what an "each other player" row takes from one is a cost.
//
// Four things differ from the opponent's side. A death with no free outlet
// on the battlefield counts edictDeathShare, the share measured in bot games.
// With one, the bot also makes the deaths that would not have come by
// themselves, each when it takes more than the creature it costs. A victim
// counts edictVictimShare, the share that would still have been there at the
// end of the window without the edict. And what an opponent's creature is
// worth is divided by the opponents in the game, as outletFeedsValue does when
// the bot casts the outlet instead of the engine, so either half of the
// combination is in the same units.
//
// The victims' deaths set off the opponents' own drains (Syr Konrad, the Grim),
// charged as a sweep's are. An engine whose first death would drain the bot
// out adds nothing.
//
// An outlet still in hand adds nothing: in the same games a bot that held one
// had no more deaths than a bot that held none. An edict engine already on
// the battlefield takes its creatures first, and a second one is worth only
// the creatures it takes beyond them.
//
// Off in BaselineConfig, and with Config.PriceEngineYield off.

// edictDeathShare is the chance that each of the bot's first edictDeathCap
// creatures stands for a death by the end of its engineTurns-th turn after
// this one. Measured without an outlet in reach
// (docs/bot-measurements/9281-its-own-edict-engine.md).
const edictDeathShare = 0.70

// edictVictimShare is the share of the opponents' creatures that are still
// on the battlefield at the end of the same window, measured in the same
// games: an edict that takes one of the others changes nothing.
const edictVictimShare = 0.57

// edictRowsFor is how many of c's edict-per-death rows see creature x of its
// controller's die.
func edictRowsFor(c, x *protocol.CardView) int {
	n := 0
	for _, pp := range edictRows(c) {
		if (pp.FiresSubtype == "" || spellOfFiresSubtype(x, pp.FiresSubtype)) &&
			!(pp.DeathPayoffOthersOnly && c.InstanceID == x.InstanceID) {
			n++
		}
	}
	return n
}

// reachesTeammate reports whether an edict row of c's takes from "each other
// player" (Grave Pact), a teammate too, and not from "each opponent" (Dictate
// of Erebos). The view says it only in the row's label.
func reachesTeammate(c *protocol.CardView) bool {
	return slices.ContainsFunc(c.AbilityRows, func(r protocol.AbilityRowView) bool {
		return r.Purpose != nil && r.Purpose.DeathPayoff && isEdict(r.Purpose) &&
			strings.Contains(strings.ToLower(r.Label), "each other player")
	})
}

// ownEdictEngineValue is what permanent c adds to the bot through its
// edict-per-death rows, beyond the edict engines it already controls.
func (p *Policy) ownEdictEngineValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceOwnEdictEngines || len(edictRows(c)) == 0 {
		return 0
	}
	var out []*protocol.CardView
	mult := 1 + deathExtraTriggers(c)
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me || b.InstanceID == c.InstanceID {
			continue
		}
		mult += deathExtraTriggers(b)
		if len(edictRows(b)) > 0 {
			out = append(out, b)
		}
	}
	with, first := p.edictYield(st, append(slices.Clone(out), c), c, mult)
	if st.deathDrainsOn(st.me, "", first, p.cfg.DrainOthersOnly) > st.myLife()-p.cfg.LifeFloor {
		return 0 // the first death it feeds on would kill the bot
	}
	without, _ := p.edictYield(st, out, c, mult)
	return max(with-without, 0)
}

// edictYield is what the edict engines take over the window, with each row
// firing mult times a death, less the life the opponents' death drains take
// for their victims (sweep_drains.go), and the creatures the first death puts
// in graveyards. Permanent cast is not counted as fodder.
func (p *Policy) edictYield(st *state, engines []*protocol.CardView, cast *protocol.CardView, mult int) (float64, map[string]bool) {
	live := 0
	for _, o := range st.opps {
		if o.Life > 0 {
			live++
		}
	}
	if len(engines) == 0 || live == 0 {
		return 0, nil
	}
	var fodder []*protocol.CardView
	outlet := false
	board := map[string][]*protocol.CardView{}
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller == st.me {
			outlet = outlet || hasSacrificeOutlet(b)
			if edictFodder(b) && b.InstanceID != cast.InstanceID && slices.ContainsFunc(engines, func(e *protocol.CardView) bool { return edictRowsFor(e, b) > 0 }) {
				fodder = append(fodder, b)
			}
			continue
		}
		if isCreature(b) {
			board[b.Controller] = append(board[b.Controller], b)
		}
	}
	worth := map[string][]float64{}
	for seat, cs := range board {
		sort.SliceStable(cs, func(i, j int) bool { return p.edictVictimWorth(st, cs[i]) < p.edictVictimWorth(st, cs[j]) })
		for _, c := range cs {
			worth[seat] = append(worth[seat], p.edictVictimWorth(st, c))
		}
	}
	sort.SliceStable(fodder, func(i, j int) bool { return st.permanentValue(fodder[i]) < st.permanentValue(fodder[j]) })
	var total float64
	var first map[string]bool
	victims := map[string]bool{}
	all, others := 0, 0 // edicts so far, and those that reach a teammate too
	for _, f := range fodder[:min(len(fodder), edictDeathCap)] {
		n, m := 0, 0
		for _, e := range engines {
			k := edictRowsFor(e, f) * mult
			n += k
			if reachesTeammate(e) {
				m += k
			}
		}
		var gain float64
		for _, o := range st.opps {
			if o.Life > 0 {
				gain += edictVictimShare * cheapestFrom(worth[o.ID], all, n) / float64(live)
				for i := all; i < min(all+n, len(board[o.ID])); i++ {
					victims[board[o.ID][i].InstanceID] = true
				}
			}
		}
		if p.cfg.TeamLosses {
			for id := range st.mates {
				gain -= edictVictimShare * cheapestFrom(worth[id], others, m)
			}
		}
		all, others = all+n, others+m
		if first == nil {
			first = maps.Clone(victims)
			first[f.InstanceID] = true
		}
		total += edictDeathShare * gain
		// The outlet makes the death that would not have come.
		if outlet {
			total += (1 - edictDeathShare) * max(gain-st.permanentValue(f), 0)
		}
	}
	drained := st.deathDrainsOn(st.me, "", victims, p.cfg.DrainOthersOnly)
	return total - edictDeathShare*edictVictimShare*st.w.LifeCostValue(st.myLife(), drained), first
}

// edictFodder reports whether the bot's own permanent c is a creature whose
// death an edict engine may count on: not the commander, nor the doubler.
func edictFodder(c *protocol.CardView) bool {
	return isCreature(c) && !c.IsCommander && deathExtraTriggers(c) == 0
}

// edictVictimWorth is what giving up creature c costs an opponent: its board
// value, and a token at TokenLossShare of it.
func (p *Policy) edictVictimWorth(st *state, c *protocol.CardView) float64 {
	v := st.permanentValue(c)
	if c.IsToken {
		v *= p.cfg.TokenLossShare
	}
	return v
}
