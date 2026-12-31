package game

// damage_amount_watch.go — DamageWatch.AtLeast (#10346): a row that sees
// only damage of at least N in one event, Dragonborn Champion's "whenever
// a source you control deals 5 or more damage to a player", set aside for
// a batch whose every damage step deals a fixed amount below N.

// damageAmountSetAsideLocked reports whether the trigger row t, which
// watches an event kind the batch causes, can be set aside because its
// amount filter excludes all the damage the batch deals: damage is the only
// kind it watches that the batch causes, every item that deals damage says
// how much it deals in one event (triggerAccess.hitMax), all of it is below
// t.DamageWatch.AtLeast, and nothing in play can make damage greater
// (damageMayGrowLocked). Prevention only makes it less.
//
// Caller must hold g.mu.
func (g *Game) damageAmountSetAsideLocked(t TriggeredAbility, emits map[EventKind]bool, dealers batchDealers) bool {
	if t.DamageWatch.AtLeast <= 0 || dealers.hitUnknown || dealers.hitMax >= t.DamageWatch.AtLeast {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventDealDamage {
			return false
		}
	}
	return !g.damageMayGrowLocked()
}

// damageMayGrowLocked reports whether something in play could replace an
// amount of damage with a greater one (CR 614.1a): a catalog replacement
// on a permanent or a command-zone source that watches damage being dealt
// (Torbran, Thane of Red Fell; Fiery Emancipation; a prevention shield is
// read the same way, which only costs a prompt), or a damage multiplier,
// addition or set (ModMultiplyDamage, ModAddDamage, ModSetDamage).
//
// Caller must hold g.mu.
func (g *Game) damageMayGrowLocked() bool {
	for i := range g.ScopedEffects {
		for _, m := range g.ScopedEffects[i].Mods {
			if m.Kind == ModMultiplyDamage || m.Kind == ModAddDamage || m.Kind == ModSetDamage {
				return true
			}
		}
	}
	if CatalogReplacements == nil {
		return false
	}
	watchesDamage := func(c *Card, key string) bool {
		for _, r := range CatalogReplacements(key) {
			if r.ActiveWhen.Active(*c) && eventKindMatches(r.Watches, RepEventDamage) {
				return true
			}
		}
		return false
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if watchesDamage(c, catalogAbilityKeyOf(c)) {
				return true
			}
		}
	}
	grows := false
	g.forEachCommandSourceLocked(func(c *Card) bool {
		if key := CatalogKey(*c); key != "" && watchesDamage(c, key) {
			grows = true
			return false
		}
		return true
	})
	return grows
}
