package game

// inverted_pumps.go — Surprise, Nerd! (S9-21, #6479):
//
//	"If a creature would get + some amount of power or toughness until end
//	 of turn, instead it gets - that amount of power or toughness."
//
// A replacement effect (CR 614.1) on the CREATION of an until-end-of-turn
// layer-7c effect: every such effect a resolving spell or ability makes is a
// ScopedEffect record with ModModifyPT mods and an UntilEndOfTurn duration
// (BoostUntilEOT, the mass pumps, exert and the rest all register through
// appendScopedEffectLocked), so the record is rewritten as it is appended.
// Each positive half is negated; a negative half is not "+ some amount" and
// is kept (+2/-1 becomes -2/-1). Nothing else in the record changes, so a
// keyword the same effect grants is still granted.
//
// Read from a permanent on the battlefield with its abilities
// (CardDef.InvertsUntilEndOfTurnPumps). Two of them change nothing more: the
// first leaves no "+" for the second to replace. A static pump, a perpetual
// one or a +1/+1 counter is not an until-end-of-turn effect and is
// untouched. The record is rewritten, not wrapped, so it is the same on-disk
// shape and a restore reads the inverted amounts.

// invertedPumpsLocked returns mods with every positive power or toughness
// change of a ModModifyPT negated when d is an until-end-of-turn duration and
// a permanent inverts such pumps; otherwise mods unchanged. It never writes
// into the caller's slice. Caller must hold g.mu.
func (g *Game) invertedPumpsLocked(mods []Mod, d Duration) []Mod {
	if d.Kind != UntilEndOfTurn || !modsPump(mods) || !g.pumpsInvertedLocked() {
		return mods
	}
	out := make([]Mod, len(mods))
	copy(out, mods)
	for i := range out {
		if out[i].Kind != ModModifyPT {
			continue
		}
		if out[i].Power > 0 {
			out[i].Power = -out[i].Power
		}
		if out[i].Toughness > 0 {
			out[i].Toughness = -out[i].Toughness
		}
	}
	return out
}

// modsPump reports whether some mod gives a positive power or toughness
// change.
func modsPump(mods []Mod) bool {
	for _, m := range mods {
		if m.Kind == ModModifyPT && (m.Power > 0 || m.Toughness > 0) {
			return true
		}
	}
	return false
}

// pumpsInvertedLocked reports whether a permanent on the battlefield has
// Surprise, Nerd!'s static. Caller must hold g.mu.
func (g *Game) pumpsInvertedLocked() bool {
	if g.Battlefield == nil || CatalogLookup == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if d := catalogDef(catalogAbilityKeyOf(c)); d != nil && d.InvertsUntilEndOfTurnPumps {
			return true
		}
	}
	return false
}
