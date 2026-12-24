package game

// turn_creature.go names a permanent that is a creature only until this
// turn ends (#7833).
//
// Characteristic.Types is the layer pass's answer to "is it a creature",
// and says nothing about how long. Bello, Bard of the Brambles makes its
// controller's big artifacts and enchantments 4/4 creatures during that
// player's turn only; a manland or a Gideon animated "until end of turn"
// is the same. At the turn's end the permanent stops being a creature, and
// an Equipment on it becomes unattached (CR 301.5c, CR 704.5n) while an
// Aura with "enchant creature" goes to the graveyard (CR 704.5m). A reader
// that prices a host for what it will still be next turn, the bot, needs to
// know.

// CreatureOnlyThisTurnForEffect reports whether c, a creature on the
// battlefield whose printed card is not one, is a creature only by effects
// that end with the current turn: a resolved effect that adds the Creature
// type until end of turn, or a layer-4 static that declares
// StaticAbility.OnlyDuringControllersTurn. False when any longer-lasting
// source makes it a creature too (a static without the declaration, a
// longer resolved effect, a perpetual change), and false when no source is
// found at all, since then nothing says it ends.
//
// The sources read are the resolved effects (ScopedEffects), the
// perpetual changes and the battlefield's catalog statics. A creature type
// given another way (a sticker, a copy effect) is not seen, so beside a
// temporary source it is missed; none such is in the catalog's decks.
//
// Caller must hold g.mu.
func (g *Game) CreatureOnlyThisTurnForEffect(c *Card) bool {
	if g == nil || c == nil || c.faceDownPermanent() {
		return false
	}
	if !containsFold(effectiveOf(c).Types, "Creature") || containsFold(printedShared(c).Types, "Creature") {
		return false
	}
	temporary := false
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		adds := false
		for _, m := range e.Mods {
			if m.Kind == ModAddTypes && containsFold(m.Types, "Creature") {
				adds = true
			}
		}
		if !adds {
			continue
		}
		applies := affectedPredicate(e.Affected)
		if e.Scope != ScopeNone {
			applies = scopePredicate(e.Scope, e.Controller)
		}
		if !applies(c, g, &Card{InstanceID: e.Source.ID, Name: e.SourceName, Controller: e.Controller}) {
			continue
		}
		if e.Duration.Kind != UntilEndOfTurn || !g.durationExpiredLocked(e.Duration, true) {
			return false
		}
		temporary = true
	}
	for i := range c.Perpetual {
		if m := c.Perpetual[i].Mod; m.Kind == ModAddTypes && containsFold(m.Types, "Creature") {
			return false
		}
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			src := &g.Battlefield.Cards[i]
			for _, ab := range staticAbilitiesOf(src) {
				if ab.Layer != Layer4Type || ab.AppliesTo == nil || ab.Apply == nil || !ab.AppliesTo(c, g, src) {
					continue
				}
				// A trial on a copy without the Creature type: does this
				// row make it one?
				trial := Characteristic{Types: withoutFold(effectiveOf(c).Types, "Creature")}
				ab.Apply(&trial, c, g, src)
				if !containsFold(trial.Types, "Creature") {
					continue
				}
				if !ab.OnlyDuringControllersTurn {
					return false
				}
				temporary = true
			}
		}
	}
	return temporary
}

// withoutFold is xs less every entry equal to drop, case folded, as a new
// slice.
func withoutFold(xs []string, drop string) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		if !containsFold([]string{x}, drop) {
			out = append(out, x)
		}
	}
	return out
}
