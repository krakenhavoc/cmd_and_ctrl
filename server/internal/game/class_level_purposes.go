package game

// ClassLevelPurposesPtr is what a Class's "{cost}: Level n" ability adds
// (#7080): the declared purposes of the triggered abilities its card
// gates at exactly level n (the CR 716.2 gate ClassLevel(n)). The view
// stamps it on the level-up row as level_adds, because a gated ability
// is not one of the permanent's abilities until the level is reached
// (activeOnly), so nothing else on the wire says what the activation
// buys. It also carries what the level's statics do, where the card says
// it: LevelStatic and an additional land play (a gated anthem is
// ClassLevelAnthems'). Triggered abilities with no declared purpose
// are left out; nil when there are none, or c has no catalog entry.
func ClassLevelPurposesPtr(c *Card, n int) []Purpose {
	if c == nil || n <= 1 {
		return nil
	}
	d := catalogDef(catalogAbilityKeyOf(c))
	if d == nil {
		return nil
	}
	gate := ClassLevel(n)
	var out []Purpose
	for _, t := range d.Triggered {
		if t.ActiveWhen == gate && !t.Purpose.IsZero() {
			out = append(out, t.Purpose)
		}
	}
	// What the level's statics do: the one its level-up row declares, and
	// an additional land play the card counts from this level.
	for i := range d.Activated {
		if a := &d.Activated[i]; a.ClassLevelTo == n && !a.LevelStatic.IsZero() {
			out = append(out, a.LevelStatic)
		}
	}
	if lp := d.ConditionalLandPlays; lp.AtLevel == n && lp.Plays > 0 {
		out = append(out, Purpose{ExtraLandDrops: lp.Plays})
	}
	return out
}
