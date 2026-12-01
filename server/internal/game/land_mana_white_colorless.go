package game

import "github.com/google/uuid"

// land_mana_white_colorless.go — Quarum Trench Gnomes (Legends, S82 OLD
// b866, #5639):
//
//	"{T}: If target Plains is tapped for mana, it produces colorless mana
//	 instead of white mana. (This effect lasts indefinitely.)"
//
// A CR 614.1a replacement on the mana production event (CR 106.12b) that
// lasts indefinitely (CR 611.2a): a ScopedEffect pinned to the one Plains
// (CR 400.7), so it ends when that land leaves the battlefield. Only WHITE
// mana is replaced, one for one: a Plains that is also a Forest keeps its
// {G}, and mana the land already makes colourless is left alone.

// ModLandManaWhiteToColorless is "if <this land> is tapped for mana, it
// produces colorless mana instead of white mana". No parameters. Pinned to
// its land through Affected (ScopeNone). A replacement kind
// (readerReplacement), never the layer pass. An on-disk identity: never
// renamed, never reused.
const ModLandManaWhiteToColorless ModKind = "landManaWhiteToColorless"

// LandProducesColorlessInsteadOfWhiteForEffect registers the replacement on
// the one land `landID`, with no duration, controlled by `controller`.
// Registers nothing for a card that is not on the battlefield. Reports
// whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) LandProducesColorlessInsteadOfWhiteForEffect(sourceID, landID, controller uuid.UUID, label string) bool {
	affected := g.PinnedObjectsLocked(landID)
	if len(affected) == 0 {
		return false
	}
	return g.appendScopedEffectLocked(sourceID, affected, ScopeNone, controller,
		[]Mod{{Kind: ModLandManaWhiteToColorless}}, g.PinnedTo(IndefiniteDuration(), landID),
		label, timeNowUnixNano())
}

// landManaWhiteToColorlessAppliesLocked: the record's land tapped for mana
// (CR 106.12) while it is producing some white mana.
func landManaWhiteToColorlessAppliesLocked(g *Game, e ScopedEffect, ev *ReplacementEvent) bool {
	if ev.Kind != RepEventProduceMana || !ev.ManaFromTap {
		return false
	}
	white := false
	for _, c := range ev.ManaColors {
		if c == "W" {
			white = true
			break
		}
	}
	return white && scopedAffectsLiveObjectLocked(g, e, ev.ManaSource)
}

// applyLandManaWhiteToColorlessLocked turns each white mana of the
// production colourless, keeping the amount.
func applyLandManaWhiteToColorlessLocked(ev *ReplacementEvent) {
	out := make([]string, len(ev.ManaColors))
	for i, c := range ev.ManaColors {
		if c == "W" {
			c = "C"
		}
		out[i] = c
	}
	ev.ManaColors = out
}
