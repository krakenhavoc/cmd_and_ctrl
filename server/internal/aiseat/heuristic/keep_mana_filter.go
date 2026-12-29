package heuristic

import "math/bits"

// keep_mana_filter.go is Config.KeepCountsFilters (#9941): a mana keep
// counts a filter (a Signet: {1}, {T}: add two mana) among its sources,
// fed by another source the same reserve takes.
//
// The keep left every filter out, since a Signet makes nothing without
// mana of its own. In seed 14711201 (round 6, seat 0) the plan was
// Aminatou, Veil Piercer {1}{W}{U}{B} → Mirrormade {1}{U}{U}, from Glacial
// Fortress, Command Tower, Dimir Signet, two Swamps and two Plains.
// Without the Signet the keep found one {U} too few for Mirrormade beside
// Aminatou, so it reserved nothing, and Aminatou's payment spent Command
// Tower and Glacial Fortress. Counted, Mirrormade keeps Glacial Fortress,
// the Signet and a Swamp to feed it, and Aminatou is paid from Command
// Tower, a Swamp and the Plains.
//
// A filter pays a coloured symbol only, with one more source the reserve
// takes beside it, at the same price, so the enumerator locks the pair
// whole or not at all: a Signet locked without its feeder is half a
// reserve. The feeder is mana the reserve already holds spare (a bounce
// land's second colour, Sol Ring's second {C}) or else the least flexible
// free source that is not itself a filter. A filter never pays the
// generic part: there two lands pay as much as a Signet and its land.
// Only a filter whose input is a single generic mana is counted; a filter
// land's {G/U} input (PlanFilterLands) is left out, as before.
//
// What stays out (#9941's second board, seed 14710203): a reserve locks a
// source whole, so it cannot tap Sol Ring for the cast and float its
// second {C} for the plan's next member. Floating for a later cast is a
// choice the engine's auto-tapper would have to make, a new seam across
// engine and bot, filed on its own as a question (#10161).

// filterSource is the keep's source for a filter that `src` models, and
// whether the keep can count it: one with a single generic mana in.
func filterSource(id string, src manaSource) (keepSource, bool) {
	if src.input != 1 || len(src.in.colored) > 0 || src.in.generic > 1 || len(src.units) < 2 {
		return keepSource{}, false
	}
	return keepSource{id: id, units: src.units, colours: unitColours(src.units), feed: src.input}, true
}

// countFilters adds the filters newManaKeep set aside to the sources.
func (k *manaKeep) countFilters() {
	k.sources = append(k.sources, k.filters...)
	k.filters = nil
}

// canFeed reports whether filter i, picked now, has mana to feed it:
// spare mana the reserve holds, or a free source that is not a filter.
func (k *manaKeep) canFeed(i int, leftover []manaUnit, free func(int) bool) bool {
	if k.sources[i].feed <= len(leftover) {
		return true
	}
	for j := range k.sources {
		if j != i && free(j) && k.sources[j].feed == 0 {
			return true
		}
	}
	return false
}

// feed pays filter i's input: from the reserve's spare mana first, the
// least flexible unit, else from the least flexible free source that is
// not a filter, whose other mana is spare after. It returns the source
// picked (none for spare mana) and the spare mana left.
func (k *manaKeep) feed(i int, leftover []manaUnit, free func(int) bool, better func(a, b int) bool) ([]keepPick, []manaUnit) {
	if len(leftover) > 0 {
		j := 0
		for n := range leftover {
			if unitColours(leftover[n:n+1]) < unitColours(leftover[j:j+1]) {
				j = n
			}
		}
		return nil, append(leftover[:j:j], leftover[j+1:]...)
	}
	best := -1
	for j := range k.sources {
		if j == i || !free(j) || k.sources[j].feed > 0 {
			continue
		}
		if best < 0 || better(j, best) {
			best = j
		}
	}
	if best < 0 {
		return nil, leftover
	}
	return []keepPick{{idx: best}}, append(leftover, k.sources[best].units[1:]...)
}

// unitColours is how many colours (and {C}) any of units can make.
func unitColours(units []manaUnit) int {
	var any manaUnit
	for _, u := range units {
		any |= u & manaAny
	}
	return bits.OnesCount32(uint32(any))
}
