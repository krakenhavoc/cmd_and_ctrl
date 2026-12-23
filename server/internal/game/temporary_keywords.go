package game

// temporary_keywords.go names the keywords a permanent has only until end
// of turn (#7243).
//
// Characteristic.Abilities is the layer pass's answer to "what keywords
// does it have", and says nothing about how long. A reader that prices a
// creature for what it will be next turn, the bot, needs to know that
// Localized Destruction's indestructible is gone at this turn's cleanup
// step (CR 514.2).

// TemporaryKeywordsForEffect lists the keywords in `c`'s effective
// abilities that a resolved effect gave it until the end of the CURRENT
// turn, in the order the effects were made. Left out: a keyword the
// permanent prints (or copied), one a longer-lasting resolved effect also
// gives it, and one it does not have any more.
//
// A keyword a static ability of another permanent gives as well (a lord)
// is not told apart: the layer pass keeps one token for both.
// Caller must hold g.mu.
func (g *Game) TemporaryKeywordsForEffect(c *Card) []string {
	if g == nil || c == nil {
		return nil
	}
	var temporary, lasting []string
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		var given []string
		for _, m := range e.Mods {
			// ModLoseAllAbilities gives keywords back in the same effect.
			switch m.Kind {
			case ModAddKeywords, ModLoseAllAbilities, ModLoseAllAbilitiesExceptMana:
				given = append(given, m.Keywords...)
			}
		}
		if len(given) == 0 {
			continue
		}
		applies := affectedPredicate(e.Affected)
		if e.Scope != ScopeNone {
			applies = scopePredicate(e.Scope, e.Controller)
		}
		if !applies(c, g, &Card{InstanceID: e.Source.ID, Name: e.SourceName, Controller: e.Controller}) {
			continue
		}
		if e.Duration.Kind == UntilEndOfTurn && g.durationExpiredLocked(e.Duration, true) {
			temporary = append(temporary, given...)
		} else {
			lasting = append(lasting, given...)
		}
	}
	if len(temporary) == 0 {
		return nil
	}
	var out []string
	has := effectiveOf(c).Abilities
	for _, kw := range temporary {
		if !containsFold(has, kw) || containsFold(lasting, kw) || containsFold(out, kw) ||
			(!c.faceDownPermanent() && containsFold(printedShared(c).Abilities, kw)) {
			continue
		}
		out = append(out, kw)
	}
	return out
}
