package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// kill_shields.go is Config.RemovalSeesShields (#8667): a destroy or a
// lethal damage pick at an opposing creature that a shield keeps is worth
// only a share of the creature.
//
// Two shields the view shows replace the kill:
//
//   - A shield counter (CR 122.1c): "If this permanent would be destroyed
//     as the result of an effect, instead remove a shield counter from
//     it" and "If damage would be dealt to this permanent, prevent that
//     damage and remove a shield counter from it." The engine's
//     (game/shield_counters.go, #2000); the view's Counters["shield"].
//   - A regeneration shield already up (CR 701.19a), which replaces the
//     creature's destruction, by an effect or by lethal damage, unless it
//     can't be regenerated: CardView.RegenerationShields and
//     CantBeRegenerated.
//   - An Aura with umbra armor (CR 702.89a), under
//     Config.ShieldsSeeUmbraArmor: CardView.UmbraArmor (umbra_armor.go,
//     #9010).
//
// damageKills and keptPickPrice read only indestructible, so Murder or
// Lightning Bolt at a creature with a shield counter was priced as the
// creature gone, when it takes only the counter. With the switch such a
// pick keeps IndestructibleShare of its price, as an indestructible one
// does (wasted_targets.go): taking the shield is something, and the
// removal still goes where it can kill. An exile or a bounce is neither a
// destruction nor damage and keeps the whole price.

// killShielded reports whether a shield c has replaces its destruction
// or prevents the damage that would kill it.
func killShielded(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	// #9010 (umbra_armor.go): umbra armor is not a regeneration, so
	// "can't be regenerated" does not stop it.
	return c.Counters["shield"] > 0 || c.RegenerationShields > 0 && !c.CantBeRegenerated || c.UmbraArmor > 0
}
