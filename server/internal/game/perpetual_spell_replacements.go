package game

// perpetual_spell_replacements.go — S82 GAP11 seam S11-03 (#6479): a
// replacement effect a card gained perpetually, applied while the card is a
// SPELL on the stack.
//
//	"Choose an instant or sorcery card in your hand. It perpetually gains
//	 'If this spell would deal noncombat damage to a permanent or player, it
//	 deals that much damage plus 2 instead.'" (Conductive Current)
//
// A perpetual grant is the card's own in every zone (perpetual.go), and an
// instant or sorcery's abilities function while it is on the stack (CR 113.6:
// "Abilities of an instant or sorcery spell usually function only while that
// object is on the stack"). A replacement effect is a static ability
// (CR 614.1), so the gained "if this spell would deal damage" applies to the
// damage the spell deals as it resolves.
//
// The replacement pipeline gathered catalog replacements from permanents, the
// command zone and an entering card's own entry clauses, never from a spell.
// This is one more source list for that gather: each spell on the stack (and
// the spell resolving now, which the stack no longer holds while its effect
// runs) contributes the replacements of its PERPETUAL grant bundles only,
// under a composite key with an empty base ("|grant:<bundle>"), so a spell's
// own printed rows are untouched. The bundle carries the replacement as data
// (AbilityGrant.Replacements, merged by the composite definition), and the
// card carries only the bundle's key in Card.Perpetual: no func on the Game,
// so the closure census does not move and the snapshot shape does not change.
// The replacement IDs are minted from the spell's object serial, exactly as a
// permanent's are, so a CR 616 prompt that pauses on them names the same
// spell after a restore.
//
// Only an instant or sorcery spell contributes (CR 113.6: a permanent
// spell's abilities function on the battlefield, and its gained entry clauses
// are gathered as it enters, perpetual_entry.go). A copy of the spell is left
// out: a perpetual change is not a copiable value
// (perpetual.go, CR 707.2), so a copy of a spell that gained the replacement
// does not deal the extra damage.

// perpetualSpellGrantKey is the composite key of the spell's perpetual grant
// bundles alone, or "" when it has none (or lost them after the grant,
// CR 613.6 as perpetualSelfGrantKeys reads it).
func perpetualSpellGrantKey(c *Card) string {
	keys := perpetualSelfGrantKeys(c)
	if len(keys) == 0 {
		return ""
	}
	grants := make([]GrantedAbility, 0, len(keys))
	for _, k := range keys {
		grants = append(grants, GrantedAbility{Key: k})
	}
	return composeAbilityKey("", grants)
}

// perpetualSpellReplacementSourcesLocked is each spell on the stack, and the
// spell resolving now, that carries a perpetual grant, with the key its
// gained replacements are read under. Each is a copy whose Controller is the
// spell's controller (CR 108.4a: the player who cast it).
//
// Caller must hold g.mu.
func (g *Game) perpetualSpellReplacementSourcesLocked() ([]Card, []string) {
	var cards []Card
	var keys []string
	add := func(c Card, item *StackItem) {
		if item == nil || item.Kind != StackItemSpell || item.IsCopy {
			return
		}
		// CR 113.6: only an instant or sorcery spell's abilities function
		// on the stack; a permanent spell's gained replacements are its
		// permanent's, and its entry clauses are gathered as it enters
		// (perpetual_entry.go).
		if !c.IsInstant() && !c.IsSorcery() {
			return
		}
		key := perpetualSpellGrantKey(&c)
		if key == "" {
			return
		}
		c.Controller = item.Controller
		cards = append(cards, c)
		keys = append(keys, key)
	}
	if g.Stack != nil {
		for i := range g.Stack.Cards {
			// Test the field in place before copying the card: a Card is
			// large, and this runs for every replacement check, so a deep
			// stack of copies made it quadratic (#7021).
			if len(g.Stack.Cards[i].Perpetual) == 0 {
				continue
			}
			c := g.Stack.Cards[i]
			item := g.StackMeta[c.InstanceID]
			if item == nil {
				// The resolving spell has left StackMeta but is still
				// the stack's card while its effect runs.
				if r := g.resolving; r != nil && r.hasCard && r.item != nil && r.card.InstanceID == c.InstanceID {
					item = r.item
				}
			}
			add(c, item)
		}
	}
	if r := g.resolving; r != nil && r.hasCard && r.item != nil && len(r.card.Perpetual) > 0 &&
		(g.Stack == nil || !g.Stack.Contains(r.card.InstanceID)) {
		add(r.card, r.item)
	}
	return cards, keys
}
