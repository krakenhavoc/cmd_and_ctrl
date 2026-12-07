package game

// static_aura_copy.go — S9-10 (#6479): an Aura's static "Enchanted
// permanent is a <card>. (It's no longer anything else.)" (Ensoul Ring).
//
// CR 707.2 and CR 613.1a: that is a copy effect, applied in layer 1, and
// CR 707.13's copy of a card defined by its name takes its copiable values
// from the Oracle reference — the catalog card pool here (catalog_card_
// copy.go, Q2 a). It is a STATIC ability (CR 611.3a), so it is not locked
// in: it applies to whatever the Aura is attached to right now and ends
// the moment the Aura leaves or moves. Its timestamp is the Aura's
// (CR 613.7e: an Aura receives a new timestamp when it becomes attached),
// so it is ordered against the duration copies by the same rule.
//
// It is read, not registered. materialiseDurationCopiesLocked collects
// one synthetic copy record per attached Aura that declares the clause and
// hands them to the duration-copy materialiser with the scoped records, so
// the stash of the pre-copy baseline (DurationCopyBase), the revert when
// the Aura goes, and the token status of the copier are the duration
// copy's own. Nothing new is stored: no Game field, no func, no snapshot
// field; the clause is data on the Aura's catalog definition
// (CardDef.EnchantedIsCopyOf).

// EnchantedCopy is CardDef.EnchantedIsCopyOf: the catalog card the
// enchanted permanent is a copy of, by oracle ID, and the printed
// sentence for the Aura's ability row.
type EnchantedCopy struct {
	OracleID string
	Label    string
}

// staticAuraCopyRecordsLocked returns one copy record for each permanent
// an Aura with a printed EnchantedIsCopyOf is attached to, timestamped as
// the Aura is (CR 613.7e). The Aura's own catalog key decides whether it
// has the clause, so an Aura that is itself a copy of something else (or
// face down) has none.
//
// Caller must hold g.mu.
func (g *Game) staticAuraCopyRecordsLocked() []*ScopedEffect {
	var out []*ScopedEffect
	for i := range g.Battlefield.Cards {
		aura := &g.Battlefield.Cards[i]
		if aura.AttachedTo.Kind != TargetCard {
			continue
		}
		def := catalogDef(CatalogKey(*aura))
		if def == nil || def.EnchantedIsCopyOf == nil {
			continue
		}
		host, ok := g.battlefieldCardLocked(aura.AttachedTo.ID)
		if !ok || host.InstanceID == aura.InstanceID {
			continue
		}
		tmpl, ok := CatalogTemplateForEffect(def.EnchantedIsCopyOf.OracleID)
		if !ok {
			continue
		}
		out = append(out, &ScopedEffect{
			Affected:  []AffectedObject{PinObject(host.InstanceID, host.EnteredBattlefieldAt)},
			Mods:      []Mod{BecomeCopyMod(SingleFacedCopiableValuesOf(tmpl))},
			Timestamp: aura.layerTimestamp(),
		})
	}
	return out
}
