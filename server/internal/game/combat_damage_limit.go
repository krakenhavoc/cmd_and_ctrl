package game

import "github.com/google/uuid"

// probedCombatDamage is the amount CombatDamageLimitsForEffect asks the
// prevention statics about: more than any "all but N" leaves.
const probedCombatDamage = 1 << 20

// CombatDamageLimitsForEffect is, for each battlefield creature a standing
// prevention covers, the most combat damage one source can deal it now
// (#7610): 0 under "prevent all damage that would be dealt to it"
// (Cho-Manno, Vigor, Iroas for an attacker), 1 under "prevent all but 1"
// (Temple Altisaur for another Dinosaur). Nil when nothing is covered.
//
// It asks each battlefield replacement whose DamageLeft says what it
// leaves whether it applies, for combat damage from no particular source.
// So a static that reads the source (Uncle Istvan's "by creatures") is
// left out, and nothing is limited while combat damage can't be prevented
// (CR 615.12). View data; the damage pass never reads it.
//
// Caller must hold g.mu (read or write).
func (g *Game) CombatDamageLimitsForEffect() map[uuid.UUID]int {
	if g == nil || g.Battlefield == nil || CatalogReplacements == nil {
		return nil
	}
	var out map[uuid.UUID]int
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		reps := CatalogReplacements(catalogAbilityKeyOf(src))
		for r := range reps {
			eff := &reps[r]
			if eff.DamageLeft == nil || eff.AppliesTo == nil || eff.FromGraveyard || !eff.ActiveWhen.Active(*src) {
				continue
			}
			for j := range g.Battlefield.Cards {
				c := &g.Battlefield.Cards[j]
				if !c.IsCreature() {
					continue
				}
				if old, ok := out[c.InstanceID]; ok && old <= *eff.DamageLeft {
					continue
				}
				ev := &ReplacementEvent{Kind: RepEventDamage, DamageTarget: c.InstanceID, DamageAmount: probedCombatDamage, IsCombatDamage: true}
				if !eff.AppliesTo(ev, g, src) || g.damageUnpreventableLocked(ev) {
					continue
				}
				if out == nil {
					out = map[uuid.UUID]int{}
				}
				out[c.InstanceID] = *eff.DamageLeft
			}
		}
	}
	return out
}
