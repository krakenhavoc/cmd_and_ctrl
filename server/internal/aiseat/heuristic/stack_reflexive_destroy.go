package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_reflexive_destroy.go is #9680: the reflexive destroy of a
// sacrifice payoff, already on the stack, takes its pick, so removal at
// that pick is worth nothing. It is read under Config.StackActivatedRemoval
// (#9574, activated_removal_doom.go), whose activated destroy it is: the
// destroy an activation declares, put on the stack once its sacrifice is
// made.
//
// Grist, the Hunger Tide's −2 reads "You may sacrifice a creature. When
// you do, destroy target creature or planeswalker." The destroy is a
// reflexive trigger (CR 603.12), put on the stack once the sacrifice is
// made. Its stack item names no row of its own: the row that declares it
// is the source's −2, whose purpose carries a sacrifice_payoff with
// destroys_creature_or_planeswalker. PriceStackDoom matched a trigger to
// a triggered row and StackDestroyRows to an enters trigger, so neither
// read it, and the pick was priced as a live permanent. At a Two-Headed
// Giant table the bot cast Generous Gift at the Ghalta, Stampede Tyrant
// its teammate's Grist trigger was destroying (judged120, seed 12012405,
// turn 8): a card spent, and a 3/3 Elephant for the opposing team.
//
// The same shape is Ruthless Lawbringer (destroy target nonland
// permanent), Cavalier of Night, Undercity Eliminator and Terror Ballista
// (destroy target creature). An indestructible pick is not counted, since
// the item may only destroy it, and a pick the payoff can't destroy (a
// land for "nonland") is not either.

// itemReflexiveDestroys reports whether triggered stack item it is the
// reflexive destroy of a sacrifice payoff on its source, with c among its
// targets (Config.StackActivatedRemoval).
func (st *state) itemReflexiveDestroys(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackActivatedRemoval || c == nil || it.Kind != "triggered" || hasKeyword(c, "indestructible") ||
		!slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool { return ref.ID == c.InstanceID }) {
		return false
	}
	// "Grist, the Hunger Tide — destroy target creature or planeswalker":
	// the item says it destroys a target.
	label := strings.ToLower(it.Label)
	if _, tail, ok := strings.Cut(label, " — "); ok {
		label = tail
	}
	if !strings.Contains(label, "destroy target") {
		return false
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		// A planeswalker whose −2 took its last loyalty is in the
		// graveyard while the trigger is on the stack (CR 704.5i).
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil {
		return false
	}
	for _, pv := range sacrificePayoffPurposes(src) {
		if sp := pv.SacrificePayoff; sp != nil && reflexiveDestroyTakes(sp, c) {
			return true
		}
	}
	return false
}

// sacrificePayoffPurposes is the purposes on src's rows and activated
// abilities that declare a sacrifice payoff.
func sacrificePayoffPurposes(src *protocol.CardView) []*protocol.PurposeView {
	var out []*protocol.PurposeView
	for i := range src.AbilityRows {
		if pv := src.AbilityRows[i].Purpose; pv != nil && pv.SacrificePayoff != nil {
			out = append(out, pv)
		}
	}
	for i := range src.ActivatedAbilities {
		if pv := src.ActivatedAbilities[i].Purpose; pv != nil && pv.SacrificePayoff != nil {
			out = append(out, pv)
		}
	}
	return out
}

// reflexivePickDestroys reports whether a pick_target whose prompt reads
// reason is the reflexive destroy of a sacrifice payoff that src's rows
// declare (#10272). Grist, the Hunger Tide's −2 is an ACTIVATED row, so
// pickDestroysOnly, which read only a source's triggered row, never saw
// its destroy: at an Emperor table (data181, seed 18120800, round 9)
// every pick in reach was the general's own or its emperor's, all were
// the flat +0.40, and the index took the emperor's commander.
func reflexivePickDestroys(src *protocol.CardView, reason string) bool {
	r := strings.ToLower(reason)
	for _, pv := range sacrificePayoffPurposes(src) {
		sp := pv.SacrificePayoff
		switch {
		case sp.DestroysCreatureOrPlaneswalker && strings.Contains(r, "target creature or planeswalker"),
			sp.DestroysNonland && strings.Contains(r, "target nonland permanent"),
			sp.DestroysCreature && strings.Contains(r, "target creature") && !strings.Contains(r, " or "):
			return true
		}
	}
	return false
}

// reflexiveDestroyTakes reports whether payoff sp destroys permanent c.
func reflexiveDestroyTakes(sp *protocol.SacrificePayoffView, c *protocol.CardView) bool {
	switch {
	case sp.DestroysCreatureOrPlaneswalker && (isCreature(c) || isType(c, "planeswalker")):
		return true
	case sp.DestroysNonland && !isLand(c):
		return true
	case sp.DestroysCreature && isCreature(c):
		return true
	}
	return false
}
