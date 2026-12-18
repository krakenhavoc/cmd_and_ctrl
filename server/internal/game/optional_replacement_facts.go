package game

// optional_replacement_facts.go — what an optional_replacement prompt
// is about, read off the paused event it carries (#2390).
//
// The prompt is one yes/no for every "may" replacement, so its kind
// does not say what the yes does. A policy that must weigh the answer
// rather than take it needs the one fact the effect knows: how many
// cards a dredge mills, and where a commander goes if its owner
// declines CR 903.9b. Both are computed from the frame on every view,
// never stored. A restore point carries the frame only when it is keyed
// (#4253, replacement_resume_keyed.go), and restore rebuilds it, so the
// facts read the same after a restore.

// DredgeOffer is N when this prompt offers a dredge — an
// optional_replacement whose effect declares ReplacementEffect.Dredge
// (CR 702.52a) — and zero on every other prompt.
func (c *PendingChoice) DredgeOffer() int {
	if c == nil || c.Kind != PendingChoiceOptionalReplacement {
		return 0
	}
	f := c.replacementResume
	if f == nil || len(f.applicable) != 1 {
		return 0
	}
	return f.applicable[0].effect.Dredge
}

// CommanderHeadedFor is where the commander goes if its owner declines
// CR 903.9b's "may": ZoneHand or ZoneLibrary, read off the paused move,
// or — for #1397's question asked before a cost is paid, whose frame
// parks an announcement rather than a move — off the destination the
// cost's caller recorded on that frame (#2420, cost_commander_choice.go).
// Empty on every other prompt.
func (c *PendingChoice) CommanderHeadedFor() ZoneKind {
	if c == nil || c.Kind != PendingChoiceOptionalReplacement {
		return ""
	}
	if parked := c.costCommanderResume; parked != nil {
		return parked.headedFor
	}
	f := c.replacementResume
	if f == nil || f.ev == nil || len(f.applicable) != 1 || !f.applicable[0].effect.commanderZone {
		return ""
	}
	return f.ev.NewZone
}

// DevourOffer is what an entry_sacrifice prompt for devour (CR 702.82a,
// #2419) is worth per creature named: N counters, and what the entering
// creature's own "for each creature it devoured" ability pays on top
// (cards drawn, life gained). All zero on every other prompt, including
// the fixed-count sacrifice lands that share the kind.
func (c *PendingChoice) DevourOffer() (n, draw, life int) {
	if c == nil || c.Kind != PendingChoiceEntrySacrifice {
		return 0, 0, 0
	}
	f := c.replacementResume
	if f == nil || len(f.applicable) != 1 {
		return 0, 0, 0
	}
	spec := f.applicable[0].effect.EntryCardChoice
	if spec == nil || spec.Devour <= 0 || spec.DevourX {
		return 0, 0, 0
	}
	return spec.Devour, spec.DevourDraw, spec.DevourLife
}

// DevourIsX reports an entry_sacrifice prompt for "Devour X, where X is
// the number of creatures devoured this way" (#6267): k creatures named
// buy k*k counters, so it has no fixed per-creature N for DevourOffer.
func (c *PendingChoice) DevourIsX() bool {
	if c == nil || c.Kind != PendingChoiceEntrySacrifice {
		return false
	}
	f := c.replacementResume
	if f == nil || len(f.applicable) != 1 {
		return false
	}
	spec := f.applicable[0].effect.EntryCardChoice
	return spec != nil && spec.DevourX
}

// DredgeOf is N when the card, in a graveyard, has dredge N (CR
// 702.52a) of its own: the largest Dredge among its catalog
// replacements, the rows the drawing player's graveyard is searched for
// when a draw is replaced (gatherGraveyardReplacementsLocked). Zero for
// every other card. A dredge granted by another permanent (The
// Necrobloom's lands) is not the card's own row and is not counted.
// Read for the view (#6900): an opponent weighing a graveyard-exile
// land reads which cards in a graveyard come back on a draw.
func DredgeOf(c *Card) int {
	if c == nil || c.FaceDown || CatalogReplacements == nil {
		return 0
	}
	n := 0
	for _, eff := range CatalogReplacements(catalogAbilityKeyOf(c)) {
		if eff.FromGraveyard && eff.Dredge > n {
			n = eff.Dredge
		}
	}
	return n
}
