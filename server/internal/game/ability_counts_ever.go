package game

import "github.com/google/uuid"

// ability_counts_ever.go — a count an ability keeps for the rest of the
// game (S8-32, #6479).
//
// The Keeper of Dark Pacts: "At the beginning of your upkeep, you lose 1
// life and draw a card. Then, double the amount of life you lose and
// cards you draw for the rest of the game from this ability. (This is
// true even if this leaves the battlefield and returns.)" The count
// belongs to the card and the ability, not to the object: it is keyed by
// the card's instance (stable across zone moves; ObjectEpoch is what
// changes, CR 400.7) and the ability's key, so it outlives the permanent
// and is read again when the card comes back. Plain data on Game,
// carried by the snapshot and by clone, rewound by undo.

// AbilityCountKey is the key of `card`'s ability `key` in
// Game.AbilityCountsEver.
func AbilityCountKey(card uuid.UUID, key string) string {
	return card.String() + "|" + key
}

// AbilityCountEver reads the game-long count of `card`'s ability `key`;
// zero when nothing has been counted.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) AbilityCountEver(card uuid.UUID, key string) int {
	if card == uuid.Nil || key == "" {
		return 0
	}
	return g.AbilityCountsEver[AbilityCountKey(card, key)]
}

// AddAbilityCountEverForEffect adds `n` to the game-long count of
// `card`'s ability `key` and returns the new count. A nil card or an
// empty key counts nothing.
//
// Caller must hold g.mu (write).
func (g *Game) AddAbilityCountEverForEffect(card uuid.UUID, key string, n int) int {
	if card == uuid.Nil || key == "" {
		return 0
	}
	if g.AbilityCountsEver == nil {
		g.AbilityCountsEver = map[string]int{}
	}
	k := AbilityCountKey(card, key)
	g.AbilityCountsEver[k] += n
	return g.AbilityCountsEver[k]
}
