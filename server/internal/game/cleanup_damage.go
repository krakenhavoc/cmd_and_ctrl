package game

// cleanup_damage.go — "damage isn't removed from this creature during
// cleanup steps" (Ancient Adamantoise, #2058).
//
// CR 514.2 removes all damage marked on permanents in the cleanup step,
// "including phased-out permanents". A printed static can exempt its own
// permanent from that sweep; nothing else about the damage changes. It is
// still marked, still counts toward lethal damage (CR 704.5g) on a later
// turn, and any other effect that removes damage (regeneration, CR 701.19)
// or any battlefield exit (clearBattlefieldDamage) still clears it.

// CatalogDamageStaysThroughCleanup reports whether a battlefield
// permanent with this catalog key keeps its marked damage through the
// CR 514.2 sweep. Populated by the cards/effects package from
// effects.Spec.DamageStaysThroughCleanup. A nil hook exempts nothing.
var CatalogDamageStaysThroughCleanup func(oracleID string) bool

// keepsDamageThroughCleanup answers the exemption for one permanent.
//
// It reads CatalogAbilityKey, so a permanent that has lost its
// abilities (CR 613.1f), or lost this one (#1859), is cleaned as usual.
// A phased-out permanent is treated as though it does not exist
// (CR 702.26b), so its static does nothing and it is always cleaned;
// callers sweeping Game.PhasedOut simply do not ask.
func (c *Card) keepsDamageThroughCleanup() bool {
	if CatalogDamageStaysThroughCleanup == nil {
		return false
	}
	key := catalogAbilityKeyOf(c)
	return key != "" && CatalogDamageStaysThroughCleanup(key)
}

// CatalogOpponentCreaturesKeepDamage reports whether a battlefield permanent
// with this catalog key makes the creatures its controller's opponents control
// keep their marked damage through the CR 514.2 sweep (Uthgardt Fury: "Damage
// isn't removed from creatures your opponents control during cleanup steps").
// Populated by the cards/effects package from
// effects.Spec.OpponentCreaturesKeepDamage. A nil hook exempts nothing.
var CatalogOpponentCreaturesKeepDamage func(oracleID string) bool

// opponentCreatureKeepsDamageLocked answers the exemption for one creature: it
// stays marked while some other permanent on the battlefield, with the static
// and not having lost it, is controlled by a player who is not the creature's
// controller. The static is read through CatalogAbilityKey as the own-damage
// one is, and a phased-out permanent has no static (CR 702.26b). Caller holds
// g.mu.
func (g *Game) opponentCreatureKeepsDamageLocked(c *Card) bool {
	if CatalogOpponentCreaturesKeepDamage == nil || !c.IsCreature() {
		return false
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if src.Controller == c.Controller {
			continue
		}
		if key := catalogAbilityKeyOf(src); key != "" && CatalogOpponentCreaturesKeepDamage(key) {
			return true
		}
	}
	return false
}
