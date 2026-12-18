package game

import "github.com/google/uuid"

// autotap_doomed.go — #6856: a permanent the cast sacrifices pays first.
//
// Mana abilities are activated while the cost is being paid, before the
// costs are paid in any order (CR 601.2g, 601.2h), and ADR 0135 §4 lets
// the auto-tapper plan the mana abilities of a permanent named to the
// cast's sacrifice cost that do not themselves sacrifice it. A player
// paying Harrow by hand taps the land they are about to sacrifice for
// mana first, because it is leaving anyway. The planner could, but ranked
// it like any other source, so a dual land named to Harrow stayed
// untapped and a basic beside it paid instead: one land lost for nothing.
//
// ORDERING ONLY, as #6690's Keep is: no candidate is added or dropped, so
// what is payable is unchanged. Doomed sits below the tiers that spend
// something besides a tap (a sacrifice, a card, energy, life) and the
// wish, and above the frozen tier, the hand's colour demand (#3604) and
// Keep, none of which means anything for a permanent that is about to
// leave the battlefield.

// stampDoomed sets Doomed on each candidate whose permanent the
// exclusions name to a sacrifice cost (FALSE, ADR 0135 §4), and clears
// its Keep: tapping it loses no later use of it.
func stampDoomed(sources []tapSource, excluded map[uuid.UUID]bool) {
	if len(excluded) == 0 {
		return
	}
	for i := range sources {
		if full, named := excluded[sources[i].CardID]; named && !full && !sources[i].LeavesHand {
			sources[i].Doomed = true
			sources[i].Keep = keepPlain
		}
	}
}
