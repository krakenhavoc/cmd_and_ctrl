package game

import (
	"maps"
	"slices"
)

// token_add_groups.go — "those tokens plus ..." replacements: the tokens a
// replacement adds to a creation (Chatterfang, Xorn, Peregrin Took).
//
// The rulings on Chatterfang, Peregrin Took, Worldwalker Helm, Stridehangar
// Automaton, Queen Allenal and Donatello, the Brains say the same thing: an
// added token has none of the ABILITIES the other tokens were created with,
// but anything else the creating effect specifies (tapped, attacking, "That
// token gains haste", "Exile that token at end of combat") applies to both.
// So an added group takes the creation's own clauses with it. What the card
// does to the tokens afterwards already reaches them through the creation's
// tail, which is told every token that landed.

// AddTokens adds n of token to the creation, made the way its first live
// group is made: "those tokens plus an additional Treasure token". When the
// creation's groups differ (one attacks one player, one another), the added
// token goes with the first.
func (ev *ReplacementEvent) AddTokens(token Card, n int) {
	if ev == nil || n <= 0 {
		return
	}
	for _, grp := range ev.TokenGroups {
		if grp.Count > 0 {
			ev.TokenGroups = append(ev.TokenGroups, grp.madeLike(token, n))
			return
		}
	}
	ev.TokenGroups = append(ev.TokenGroups, TokenGroup{Template: token, Count: n})
}

// AddThatManyTokens adds as many of token as the creation makes: "those
// tokens plus that many 1/1 green Squirrel creature tokens". Each group is
// matched by as many made the same way, so of two tokens attacking two
// players each brings its own.
func (ev *ReplacementEvent) AddThatManyTokens(token Card) {
	if ev == nil {
		return
	}
	var added []TokenGroup
	for _, grp := range ev.TokenGroups {
		if grp.Count <= 0 {
			continue
		}
		more := grp.madeLike(token, grp.Count)
		if i := slices.IndexFunc(added, more.madeTheSameWay); i >= 0 {
			added[i].Count += more.Count
			continue
		}
		added = append(added, more)
	}
	ev.TokenGroups = append(ev.TokenGroups, added...)
}

// madeLike is a group of n of token carrying grp's creation clauses: tapped,
// entering counters, what it attacks or blocks, and the permanent it was
// created with. Granted keywords are abilities and stay behind (the ruling
// above); an Aura's host is that Aura's own; and the caller's Tag names the
// caller's own tokens (TokenGroup.Tag).
func (grp TokenGroup) madeLike(token Card, n int) TokenGroup {
	return TokenGroup{
		Template:       token,
		Count:          n,
		Entry:          TokenEntryOptions{Tapped: grp.Entry.Tapped, Counters: maps.Clone(grp.Entry.Counters)},
		Attacking:      grp.Attacking,
		AttackOpponent: grp.AttackOpponent,
		CreatedWith:    grp.CreatedWith,
		Blocking:       grp.Blocking,
	}
}

// madeTheSameWay reports whether two groups madeLike built carry the same
// clauses.
func (grp TokenGroup) madeTheSameWay(o TokenGroup) bool {
	return grp.Entry.Tapped == o.Entry.Tapped && maps.Equal(grp.Entry.Counters, o.Entry.Counters) &&
		grp.Attacking == o.Attacking && grp.AttackOpponent == o.AttackOpponent &&
		grp.CreatedWith == o.CreatedWith && grp.Blocking == o.Blocking
}
