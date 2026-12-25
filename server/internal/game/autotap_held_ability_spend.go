package game

// autotap_held_ability_spend.go — tap50 (#8226): restricted mana left
// for a held ability it can pay for.
//
// tap24 weighs the payer's on-board activated abilities beside the cards
// in hand, and #7676 plans a held card under its own cast's spend
// context so restricted mana counts exactly when it admits that card.
// A held ability had no context, so the planner refused every
// restricted source for it: Secluded Courtyard's "or activate an ability
// of a creature of the chosen type", Eldrazi Temple's colorless-Eldrazi
// abilities and a Powerstone read as paying no held ability. With
// Secluded Courtyard (Elf), a Forest, Ezuri on the battlefield and a
// held {B} Elf, a {1} then tapped the Courtyard, where the Forest pays it
// and the Courtyard still pays either the Elf or Ezuri's {G}.
//
// ORDERING ONLY, as #7676 is: the judge asks one more question
// correctly, and every comparison still asks heldThrift.noDearerThan.

import "github.com/google/uuid"

// heldAbilityRow names one held ability: its permanent and its index
// among that permanent's activated abilities.
type heldAbilityRow struct {
	source uuid.UUID
	index  int
}

// abilityWish is restrictedWish for a held ability: the wish its solve
// plans under, with the activation's own spend context, or nil when the
// row can't be found or its context limits the sources outright.
func (j *heldJudge) abilityWish(h heldCard) *autoTapWish {
	m := j.wish.held
	row := heldAbilityRow{source: h.abilitySource, index: h.abilityIndex}
	w, ok := m.abilities[row]
	if !ok {
		if ctx, found := j.g.heldAbilitySpendLocked(row); found {
			ctx = ctx.PaidBy(j.controller)
			if ctx.SourceOnly == 0 && !ctx.NoMana {
				ctx.wish = nil
				w = &autoTapWish{spend: ctx, g: j.g, controller: j.controller, sources: NewCastManaSourceMemo(j.g, j.sources), needs: j.wish.needs}
			}
		}
		if m.abilities == nil {
			m.abilities = map[heldAbilityRow]*autoTapWish{}
		}
		m.abilities[row] = w
	}
	if w != nil {
		w.tapped, w.pairs = j.tapped, false
	}
	return w
}

// heldAbilitySpendLocked is the spend context the activation of `row`
// pays under, built as ActivateCatalogAbility builds it: the source
// permanent, the row's origin and reminder text, and its power-up,
// equip, Class-level, {X} and {C} bits.
//
// Caller must hold g.mu.
func (g *Game) heldAbilitySpendLocked(row heldAbilityRow) (ManaSpendContext, bool) {
	c, ok := g.battlefieldCardLocked(row.source)
	if !ok {
		return ManaSpendContext{}, false
	}
	abs, origins := ActivatedAbilitiesWithOrigins(*c)
	if row.index < 0 || row.index >= len(abs) {
		return ManaSpendContext{}, false
	}
	ab := abs[row.index]
	ctx := ManaSpendForAbilityRow(*c, origins.At(row.index))
	ctx.PowerUp = ab.PowerUp
	ctx.Equip = ab.Equip
	ctx.ClassLevel = ab.ClassLevel
	ctx.CostHasX = ab.Cost.XSlots() > 0
	ctx.CostHasC = CostStringHasColorless(ab.Cost.Mana)
	return ctx, true
}
