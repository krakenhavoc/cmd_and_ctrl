package game

// shared_equipment_bonuses.go — "Other creatures you control gain all
// bonuses conferred by equipment attached to this creature." (The Kami
// Knight, S82 seam S10-14, #6479).
//
// # The reading
//
// The owner's Q27 reading (docs/rulings/un-readings.md): "bonuses conferred
// by equipment" are the parts of an attached Equipment's equipped-creature
// effects that raise power or toughness or grant a keyword or an ability;
// restrictions and penalties are not bonuses.
//
// # The shape
//
// The sharing creature declares StaticAbility.SharesEquipmentBonuses, plain
// data whose AppliesTo names the recipients. On every layer pass this
// file's source list walks each such creature, each Equipment attached to
// it, and each of the Equipment's battlefield statics that is an
// EQUIPPED-CREATURE effect: one that applies to the sharer while the
// Equipment is attached to it and would not if the Equipment were attached
// to nothing. Every such static is lent as one sharedBonusEffect, in the
// static's own layer and at the Equipment's own timestamp (CR 613.7e), so
// it sorts in its bucket exactly as the Equipment's effect on the sharer
// does.
//
// A lent effect applies the static to a scratch copy of the recipient's
// characteristic and keeps only the bonus half of the difference: power
// and toughness are raised to the scratch values when those are higher,
// and every keyword token and granted bundle the scratch gained is added.
// A lowered value, a lost ability, a restriction, a type, a colour or a
// requirement is not a bonus and is dropped, so "+2/-1" lends +2/+0 and
// "can't block" lends nothing.
//
// Only layers 6, 7b and 7c can hold a bonus; a static in any other layer
// is not lent. A static that removes or borrows abilities is not lent
// either: removal is never a bonus, and a borrow's lent rows are written
// in the borrow step, which this does not reach.
//
// # Silencing
//
// The lent effect's source is the sharer (effectSourceLocked), so a sharer
// that has lost its abilities lends nothing from the layer that removed
// them on (CR 613.6). An Equipment that has lost its abilities confers no
// bonus on the sharer, so it lends none: AppliesTo asks.

// sharedBonusEffect is one Equipment static lent through a sharer.
type sharedBonusEffect struct {
	// inner is the Equipment's static, with the Equipment as its source.
	inner staticContinuousEffect
	// sharer is the creature the Equipment is attached to, and share its
	// SharesEquipmentBonuses static (the recipients).
	sharer *Card
	share  StaticAbility
}

func (e sharedBonusEffect) Layer() (Layer, SubLayer) { return e.inner.Layer() }
func (e sharedBonusEffect) Timestamp() int64         { return e.inner.Timestamp() }
func (e sharedBonusEffect) RemovesAbilities() bool   { return false }
func (e sharedBonusEffect) ContinuesAfterRemoval() bool {
	return false
}

func (e sharedBonusEffect) AppliesTo(target *Card, g *Game) bool {
	if target == nil || e.sharer == nil || target.InstanceID == e.sharer.InstanceID {
		return false
	}
	if e.share.AppliesTo == nil || !e.share.AppliesTo(target, g, e.sharer) {
		return false
	}
	equipment := e.inner.source
	if equipment == nil || equipment.HasLostAllAbilities() || !equipment.IsAttachedTo(e.sharer.InstanceID) {
		return false
	}
	return e.inner.AppliesTo(e.sharer, g)
}

func (e sharedBonusEffect) Apply(c *Characteristic, target *Card, g *Game) {
	scratch := c.clone()
	e.inner.Apply(&scratch, target, g)
	if scratch.Power > c.Power {
		c.Power = scratch.Power
	}
	if scratch.Toughness > c.Toughness {
		c.Toughness = scratch.Toughness
	}
	// Every token the scratch gained, as many times as it gained it (a
	// cumulative keyword lent twice is two instances).
	have := make(map[string]int, len(c.Abilities))
	for _, a := range c.Abilities {
		have[a]++
	}
	for _, a := range scratch.Abilities {
		if have[a] > 0 {
			have[a]--
			continue
		}
		c.Abilities = AppendKeywordAbility(c.Abilities, a)
	}
	for _, gr := range scratch.GrantedAbilities {
		if !containsGrant(c.GrantedAbilities, gr) {
			c.GrantedAbilities = append(c.GrantedAbilities, gr)
		}
	}
}

// containsGrant reports whether `list` already has the grant.
func containsGrant(list []GrantedAbility, gr GrantedAbility) bool {
	for _, x := range list {
		if x.Key == gr.Key && x.Source == gr.Source {
			return true
		}
	}
	return false
}

// sharedBonusLayer reports whether a static's layer can hold a bonus.
func sharedBonusLayer(ab StaticAbility) bool {
	switch ab.Layer {
	case Layer6Ability:
		return true
	case Layer7PT:
		return ab.SubLayer == SubLayer7B_Set || ab.SubLayer == SubLayer7C_Modify
	}
	return false
}

// sharedEquipmentBonusEffectsLocked is the source list: one lent effect
// per equipped-creature static of each Equipment attached to a creature
// that shares its Equipment's bonuses. A board with no sharer pays one
// static walk per permanent that has statics.
//
// Caller must hold g.mu in write mode (the layer pass).
func (g *Game) sharedEquipmentBonusEffectsLocked() []ContinuousEffect {
	if g.Battlefield == nil || CatalogStaticAbilities == nil {
		return nil
	}
	var out []ContinuousEffect
	for i := range g.Battlefield.Cards {
		sharer := &g.Battlefield.Cards[i]
		var share StaticAbility
		found := false
		for _, ab := range staticAbilitiesOf(sharer) {
			if ab.SharesEquipmentBonuses {
				share, found = ab, true
				break
			}
		}
		if !found {
			continue
		}
		for j := range g.Battlefield.Cards {
			eq := &g.Battlefield.Cards[j]
			if j == i || !eq.IsAttachedTo(sharer.InstanceID) || !eq.HasSubtype("Equipment") {
				continue
			}
			ts := eq.layerTimestamp()
			detached := *eq
			detached.AttachedTo = TargetRef{}
			for _, ab := range staticAbilitiesOf(eq) {
				if !sharedBonusLayer(ab) || ab.AppliesTo == nil || ab.RemovesAbilities || ab.Borrows != nil ||
					!StaticFunctionsFromZone(ab, ZoneBattlefield) || ab.AffectsSpells || ab.GrantZone != "" || len(ab.AffectsZones) > 0 {
					continue
				}
				// An equipped-creature effect: it reaches the sharer
				// because the Equipment is attached to it.
				if ab.AppliesTo(sharer, g, &detached) {
					continue
				}
				out = append(out, sharedBonusEffect{
					inner:  staticContinuousEffect{ability: ab, source: eq, timestamp: staticTimestamp(eq, ab, ts), live: true},
					sharer: sharer,
					share:  share,
				})
			}
		}
	}
	return out
}
